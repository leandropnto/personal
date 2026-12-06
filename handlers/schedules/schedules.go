package schedules

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	var query struct {
		Trainer string `json:"trainer"`
	}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	trainers, err := models.VisibleTrainers(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Schedules/Index", inertia.Props{"trainers": trainers, "today": date.Of(date.Now(r).In(services.From(r).Location)), "selectedTrainer": query.Trainer})
}

func Show(r *web.Request) *web.Response {
	trainerID := r.PathValue("trainer")
	if err := auth.Authorize(r, models.ViewTrainer(r, trainerID)); err != nil {
		return web.Fail(err)
	}
	trainer, err := model.Find[models.Trainer](r, trainerID)
	if err != nil {
		return web.Fail(err)
	}
	if err := trainer.LoadPhotoURL(r); err != nil {
		return web.Fail(err)
	}
	workDate, err := date.Parse(r.PathValue("date"))
	if err != nil || workDate.Year < 1 {
		return web.Abort(404)
	}
	snapshot, err := actions.ReadSchedule(r, trainerID, workDate)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	var stored *models.ScheduleDay
	offerings := []models.Offering{}
	bookings := []models.Booking{}
	availability := map[string][]models.Slot{}
	if err == nil {
		stored = &snapshot.Day
		offerings, bookings = snapshot.Offerings, snapshot.Bookings
		for _, offering := range offerings {
			availability[offering.ServiceID] = models.AvailableSlots(snapshot.Day, offering, bookings)
		}
	}
	user := models.CurrentUser(r)
	canManage := auth.Authorize(r, models.ManageTrainer(r, trainerID)) == nil
	students := []models.Student{}
	if user.Role == models.Administrator {
		students, err = model.Query[models.Student]().OrderBy("name").OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	if user.Role == models.StudentRole {
		bookings = []models.Booking{}
	}
	studentNames := map[string]string{}
	if canManage && stored != nil {
		names, err := db.Select[struct {
			ID   string
			Name string
		}](r, `SELECT DISTINCT s.id, s.name FROM students s JOIN bookings b ON b.student_id = s.id WHERE b.schedule_day_id = ?`, stored.ID)
		if err != nil {
			return web.Fail(err)
		}
		for _, name := range names {
			studentNames[name.ID] = name.Name
		}
	}
	props := inertia.Props{"trainer": trainer, "date": workDate, "day": stored, "offerings": offerings, "bookings": bookings, "availability": availability, "canManage": canManage, "canBook": auth.Authorize(r, models.BookSession()) == nil, "students": students, "studentNames": studentNames}
	if r.WantsJSON() {
		return web.JSON(props)
	}
	return inertia.Render("Schedules/Show", props)
}

func Store(r *web.Request) *web.Response  { return save(r, false) }
func Update(r *web.Request) *web.Response { return save(r, true) }

func save(r *web.Request, update bool) *web.Response {
	trainerID := r.PathValue("trainer")
	if err := auth.Authorize(r, models.ManageTrainer(r, trainerID)); err != nil {
		return web.Fail(err)
	}
	workDate, err := date.Parse(r.PathValue("date"))
	if err != nil || workDate.Year < 1 {
		return web.Abort(404)
	}
	form, err := r.Validate[actions.DayInput]()
	if err != nil {
		return web.Fail(err)
	}
	day, err := actions.SaveDay(r, trainerID, workDate, form, update)
	if err != nil {
		return handlers.Fail(r, err)
	}
	if r.WantsJSON() {
		if update {
			return web.JSON(day)
		}
		return web.JSON(day).WithStatus(201)
	}
	inertia.Flash(r, "success", "Agenda salva.")
	return web.Redirect("/trainers/" + trainerID + "/schedule/" + workDate.String())
}
