package actions

import (
	"app/models"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type BookingInput struct {
	StudentID string `json:"student_id"`
	ServiceID string `json:"service_id"`
	Start     string `json:"start"`
}

type Details struct {
	ID          string    `json:"id"`
	TrainerName string    `json:"trainer_name"`
	WorkDate    date.Date `json:"work_date"`
	ServiceID   string    `json:"service_id"`
	StartMinute int       `json:"start_minute"`
	EndMinute   int       `json:"end_minute"`
}

func (f *BookingInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StudentID, rule.Max(255)),
		rule.Field(&f.ServiceID, rule.Required, rule.Max(255)),
		rule.Field(&f.Start, rule.Required, rule.DateFormat("15:04")),
	)
}

func PrepareBooking(r *web.Request, form *BookingInput) (*date.Date, error) {
	user := models.CurrentUser(r)
	if user.Role == models.StudentRole {
		if form.StudentID != "" {
			return nil, invalid("student_id", "A reserva usa o aluno da sua conta")
		}
		form.StudentID = *user.StudentID
	}
	if form.StudentID == "" {
		return nil, invalid("student_id", "Escolha o aluno")
	}
	workDate, err := date.Parse(r.PathValue("date"))
	if err != nil || workDate.Year < 1 {
		return nil, invalid("date", "Data Inválida")
	}

	return &workDate, nil
}

func ListDetails(r *web.Request) ([]Details, error) {
	user := models.CurrentUser(r)
	if user.Role != models.StudentRole || user.StudentID == nil {
		return nil, invalid("Role", "Access denied")
	}
	bookings, err := db.Select[Details](r, `SELECT b.id, t.name AS trainer_name, d.work_date, o.service_id, b.start_minute, b.end_minute
		FROM bookings b JOIN schedule_days d ON d.id = b.schedule_day_id
		JOIN trainers t ON t.id = d.trainer_id JOIN offerings o ON o.id = b.offering_id
		WHERE b.student_id = ? ORDER BY d.work_date, b.start_minute, b.id`, *user.StudentID)

	if err != nil {
		return nil, err
	}

	return bookings, nil
}
