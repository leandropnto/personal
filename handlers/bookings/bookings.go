package bookings

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.BookSession()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.BookingInput]()
	if err != nil {
		return web.Fail(err)
	}

	workDate, err := actions.PrepareBooking(r, &form)
	if err != nil {
		return web.Fail(err)
	}

	booking, err := actions.Reserve(r, r.PathValue("trainer"), *workDate, form.StudentID, form.ServiceID, form.Start)
	if err != nil {
		return handlers.Fail(r, err)
	}

	if r.WantsJSON() {
		return web.JSON(booking).WithStatus(201)
	}

	inertia.Flash(r, "success", "Sessão reservada.")
	return web.Redirect("/trainers/" + r.PathValue("trainer") + "/schedule/" + workDate.String())
}

type Details struct {
	ID          string    `json:"id"`
	TrainerName string    `json:"trainer_name"`
	WorkDate    date.Date `json:"work_date"`
	ServiceID   string    `json:"service_id"`
	StartMinute int       `json:"start_minute"`
	EndMinute   int       `json:"end_minute"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.StudentRole || user.StudentID == nil {
		return web.Abort(403)
	}
	bookings, err := db.Select[Details](r, `SELECT b.id, t.name AS trainer_name, d.work_date, o.service_id, b.start_minute, b.end_minute
		FROM bookings b JOIN schedule_days d ON d.id = b.schedule_day_id
		JOIN trainers t ON t.id = d.trainer_id JOIN offerings o ON o.id = b.offering_id
		WHERE b.student_id = ? ORDER BY d.work_date, b.start_minute, b.id`, *user.StudentID)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(bookings)
	}
	return inertia.Render("Bookings/Index", inertia.Props{"bookings": bookings})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.StudentRole || user.StudentID == nil {
		return web.Abort(403)
	}
	if err := actions.CancelBooking(r, *user.StudentID, r.PathValue("booking")); err != nil {
		return handlers.Fail(r, err)
	}
	if r.WantsJSON() {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Reserva cancelada. O horário está disponível novamente.")
	return web.Redirect("/me/bookings")
}
