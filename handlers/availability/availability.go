package availability

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	trainerID := r.PathValue("trainer")
	if err := auth.Authorize(r, models.ViewTrainer(r, trainerID)); err != nil {
		return web.Fail(err)
	}
	workDate, err := date.Parse(r.PathValue("date"))
	if err != nil || workDate.Year < 1 {
		return web.Abort(404)
	}
	var query struct {
		ServiceID string `json:"service_id"`
	}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	if query.ServiceID == "" {
		return web.Invalid("service_id", "Informe o serviço.")
	}
	snapshot, err := actions.ReadSchedule(r, trainerID, workDate)
	if err != nil {
		return web.Fail(err)
	}
	for _, offering := range snapshot.Offerings {
		if offering.ServiceID == query.ServiceID {
			return web.JSON(models.AvailableSlots(snapshot.Day, offering, snapshot.Bookings))
		}
	}
	return web.Invalid("service_id", "Este serviço não é oferecido nesta data.")
}
