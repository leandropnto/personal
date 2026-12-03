package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/services"
)

type DayInput struct {
	Start    string         `json:"start"`
	End      string         `json:"end"`
	Services []ServiceInput `json:"services"`
}

type DaySchedule struct {
	Day       models.ScheduleDay
	Offerings []models.Offering
	Bookings  []models.Booking
}

func ReadSchedule(ctx context.Context, trainerID string, workDate date.Date) (DaySchedule, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (DaySchedule, error) {
		day, err := model.Query[models.ScheduleDay]().WhereEq("trainer_id", trainerID).WhereEq("work_date", workDate).SharedLock().First(ctx)
		if err != nil {
			return DaySchedule{}, err
		}
		offerings, err := model.Query[models.Offering]().WhereEq("schedule_day_id", day.ID).OrderBy("service_id").OrderBy("id").Get(ctx)
		if err != nil {
			return DaySchedule{}, err
		}
		bookings, err := model.Query[models.Booking]().WhereEq("schedule_day_id", day.ID).OrderBy("start_minute").OrderBy("id").Get(ctx)
		return DaySchedule{Day: day, Offerings: offerings, Bookings: bookings}, err
	})
}

func (f *DayInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Start, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.End, rule.Required, rule.Regex(`^(?:[01][0-9]|2[0-3]):[0-5][0-9]$|^24:00$`)),
		rule.Field(&f.Services, rule.Max(100)),
	)
}

type ServiceInput struct {
	ServiceID       string `json:"service_id"`
	DurationMinutes int    `json:"duration_minutes"`
	Quantity        int    `json:"quantity"`
}

func (f *ServiceInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ServiceID, rule.Required, rule.Max(255)),
		rule.Field(&f.DurationMinutes, rule.Required, rule.Between(1, 1440)),
		rule.Field(&f.Quantity, rule.Required, rule.Between(1, 10000)),
	)
}

func SaveDay(ctx context.Context, trainerID string, workDate date.Date, input DayInput, update bool) (models.ScheduleDay, error) {
	start, err := models.ParseClock(input.Start)
	if err != nil || start >= 1440 {
		return models.ScheduleDay{}, invalid("start", "Informe um horário de início válido.")
	}
	end, err := models.ParseClock(input.End)
	if err != nil || end <= start {
		return models.ScheduleDay{}, invalid("end", "O término deve ser depois do início.")
	}
	seen := map[string]bool{}
	for i, service := range input.Services {
		id := strings.TrimSpace(service.ServiceID)
		if id == "" || seen[id] || service.DurationMinutes <= 0 || service.DurationMinutes > end-start || service.Quantity <= 0 {
			return models.ScheduleDay{}, invalid(fmt.Sprintf("services.%d.service_id", i), "Use serviços distintos, com duração que caiba na jornada e quantidade positiva.")
		}
		seen[id] = true
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ScheduleDay, error) {
		if _, err := model.Find[models.Trainer](ctx, trainerID); err != nil {
			return models.ScheduleDay{}, err
		}
		day := models.ScheduleDay{TrainerID: trainerID, WorkDate: workDate, StartMinute: start, EndMinute: end}
		bookings := []models.Booking{}
		previous := []models.Offering{}
		if update {
			stored, err := model.Query[models.ScheduleDay]().WhereEq("trainer_id", trainerID).WhereEq("work_date", workDate).LockForUpdate().First(ctx)
			if err != nil {
				return day, err
			}
			day.ID, day.CreatedAt = stored.ID, stored.CreatedAt
			bookings, err = model.Query[models.Booking]().WhereEq("schedule_day_id", day.ID).Get(ctx)
			if err != nil {
				return day, err
			}
			previous, err = model.Query[models.Offering]().WhereEq("schedule_day_id", day.ID).Get(ctx)
			if err != nil {
				return day, err
			}
			proposed := make([]models.Offering, 0, len(input.Services))
			for _, service := range input.Services {
				for _, old := range previous {
					if old.ServiceID == strings.TrimSpace(service.ServiceID) {
						proposed = append(proposed, models.Offering{ID: old.ID, ServiceID: old.ServiceID, DurationMinutes: service.DurationMinutes, Quantity: service.Quantity})
					}
				}
			}
			if !models.PreservesBookings(day, proposed, bookings) {
				return day, conflict("services", "A alteração conflita com reservas confirmadas. Preserve os horários, serviços e vagas reservados.")
			}
			if err := model.Save(ctx, &day); err != nil {
				return day, err
			}
		} else if err := model.Create(ctx, &day); err != nil {
			if db.IsUniqueViolation(err) {
				return day, conflict("date", "Este dia já está configurado.")
			}
			return day, err
		}
		for _, service := range input.Services {
			offering := models.Offering{ScheduleDayID: day.ID, ServiceID: strings.TrimSpace(service.ServiceID), DurationMinutes: service.DurationMinutes, Quantity: service.Quantity}
			for _, old := range previous {
				if old.ServiceID == offering.ServiceID {
					offering.ID = old.ID
				}
			}
			if offering.ID == 0 {
				err = model.Create(ctx, &offering)
			} else {
				err = model.Save(ctx, &offering)
			}
			if err != nil {
				return day, err
			}
		}
		for _, old := range previous {
			if !seen[old.ServiceID] {
				if err := model.Delete(ctx, &old); err != nil {
					return day, err
				}
			}
		}
		return day, nil
	})
}

func Reserve(ctx context.Context, trainerID string, workDate date.Date, studentID, serviceID, start string) (models.Booking, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Booking, error) {
		booking := models.Booking{}
		day, err := model.Query[models.ScheduleDay]().WhereEq("trainer_id", trainerID).WhereEq("work_date", workDate).LockForUpdate().First(ctx)
		if err != nil {
			return booking, err
		}
		if _, err := model.Find[models.Student](ctx, studentID); err != nil {
			return booking, err
		}
		offering, err := model.Query[models.Offering]().WhereEq("schedule_day_id", day.ID).WhereEq("service_id", serviceID).First(ctx)
		if err != nil {
			return booking, err
		}
		bookings, err := model.Query[models.Booking]().WhereEq("schedule_day_id", day.ID).Get(ctx)
		if err != nil {
			return booking, err
		}
		minute, err := models.ParseClock(start)
		if err != nil {
			return booking, invalid("start", "Informe um horário válido.")
		}
		if !slices.ContainsFunc(models.AvailableSlots(day, offering, bookings), func(slot models.Slot) bool { return slot.Start == start }) {
			return booking, conflict("start", "Este horário não está mais disponível ou as vagas do serviço acabaram.")
		}
		booking = models.Booking{ID: uuid.NewString(), ScheduleDayID: day.ID, OfferingID: offering.ID, StudentID: studentID, StartMinute: minute, EndMinute: minute + offering.DurationMinutes}
		if err := model.Create(ctx, &booking); err != nil {
			return models.Booking{}, err
		}
		return booking, nil
	})
}

func CancelBooking(ctx context.Context, studentID, bookingID string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		booking, err := model.Query[models.Booking]().WhereEq("student_id", studentID).Find(ctx, bookingID)
		if err != nil {
			return err
		}
		day, err := model.Query[models.ScheduleDay]().LockForUpdate().Find(ctx, booking.ScheduleDayID)
		if err != nil {
			return err
		}
		booking, err = model.Query[models.Booking]().WhereEq("student_id", studentID).Find(ctx, bookingID)
		if err != nil {
			return err
		}
		now := date.Now(ctx).In(services.From(ctx).Location)
		startsAt := day.WorkDate.In(now.Location()).Add(time.Duration(booking.StartMinute) * time.Minute)
		if !now.Before(startsAt) {
			return conflict("booking", "Não é possível cancelar uma sessão que já começou.")
		}
		return model.Delete(ctx, &booking)
	})
}
