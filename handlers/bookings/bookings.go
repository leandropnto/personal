package bookings

import (
	"go.laravel.com/auth"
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

func Index(r *web.Request) *web.Response {
	bookings, err := actions.ListDetails(r)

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
