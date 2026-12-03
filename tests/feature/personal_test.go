package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdministratorCanCreateProfilesAndAccounts(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
	staff := client.ActingAs(&admin)
	staff.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	staff.PostJSON("/trainers", map[string]any{"id": "trainer-1", "name": "Carlos", "email": "carlos@example.com"}).AssertCreated().AssertJSONPath("phone", nil)
	staff.PutJSON("/trainers/trainer-1", map[string]any{"name": "Carlos Silva", "email": "carlos@example.com", "phone": "11999999999"}).AssertOK()
	staff.PostJSON("/students", studentInput("ana")).AssertCreated().AssertJSONPath("weight_grams", 65500)
	client.AssertDatabaseHas("students", db.Values{"id": "ana", "height_millimeters": 1700})
	staff.PostJSON("/accounts", map[string]any{"name": "Ana", "email": "ana@example.com", "username": "ANA", "password": "a long student password", "role": models.StudentRole, "student_id": "ana"}).AssertCreated().AssertJSONMissingPath("password").AssertJSONPath("username", "ana")
	account, err := model.Query[models.User]().WhereEq("username", "ana").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("a long student password", account.Password) {
		t.Fatal("password was not hashed")
	}
	staff.PostJSON("/accounts", map[string]any{"name": "Ana duplicada", "email": "ana2@example.com", "username": "ana2", "password": "a long student password", "role": models.StudentRole, "student_id": "ana"}).AssertConflict()
	staff.PostJSON("/accounts", map[string]any{"name": "Sem vínculo", "email": "missing@example.com", "username": "missing", "password": "a long student password", "role": models.StudentRole}).AssertUnprocessable()
	staff.PostJSON("/accounts", map[string]any{"name": "Administrador", "email": "admin2@example.com", "username": "admin2", "password": "short", "role": models.Administrator}).AssertUnprocessable()
	staff.Get("/accounts").AssertOK().AssertInertia("Accounts/Index")
	staff.Get("/accounts/create").AssertOK().AssertInertia("Accounts/Create")
	staff.Get("/students/create").AssertOK().AssertInertia("Students/Create")
	staff.Get("/trainers/create").AssertOK().AssertInertia("Trainers/Form")
}

func TestLoginUsesLaravelSessionsAndLogoutRevokesAccess(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "a long admin password")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(user *models.User) {
		user.Role = models.Administrator
		user.Username = new("admin")
		user.Password = password
	})
	client.From("/login").Post("/login", url.Values{"username": {"admin"}, "password": {"wrong"}}).AssertRedirectBackWithErrors("username")
	client.Post("/login", url.Values{"username": {"ADMIN"}, "password": {"a long admin password"}}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.Get("/login").AssertRedirect("/dashboard")
	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.GetJSON("/accounts").AssertUnauthorized()
}

func TestRoleAndSupportBoundaries(t *testing.T) {
	client := tests.New(t)
	one, two := client.Create(factories.Trainer), client.Create(factories.Trainer)
	support := client.Create(factories.User, func(user *models.User) { user.Role = models.Support })
	admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
	trainer := client.Create(factories.User, func(user *models.User) { user.Role = models.TrainerRole; user.TrainerID = &one.ID })
	student := client.Create(factories.Student)
	learner := client.Create(factories.User, func(user *models.User) { user.Role = models.StudentRole; user.StudentID = &student.ID })
	client.Create(factories.SupportTrainer, func(link *models.SupportTrainer) { link.UserID = support.ID; link.TrainerID = one.ID })
	oneDay, twoDay := "/trainers/"+one.ID+"/schedule/2099-01-01", "/trainers/"+two.ID+"/schedule/2099-01-01"
	client.ActingAs(&support).Get(oneDay).AssertOK()
	client.ActingAs(&support).Get(twoDay).AssertNotFound()
	client.ActingAs(&trainer).PostJSON(twoDay, dayInput()).AssertNotFound()
	client.ActingAs(&support).PostJSON("/trainers", map[string]string{}).AssertForbidden()
	client.ActingAs(&learner).GetJSON("/students").AssertForbidden()
	client.ActingAs(&learner).GetJSON("/accounts").AssertForbidden()
	client.ActingAs(&learner).PostJSON(oneDay, dayInput()).AssertNotFound()
	client.ActingAs(&learner).Get(oneDay).AssertOK().AssertInertia("Schedules/Show")
	client.ActingAs(&admin).PutJSON("/accounts/"+strconv.FormatInt(support.ID, 10)+"/trainers", map[string]any{"trainer_ids": []string{two.ID}}).AssertNoContent()
	client.ActingAs(&support).Get(oneDay).AssertNotFound()
	client.ActingAs(&support).Get(twoDay).AssertOK()
	client.ActingAs(&admin).PutJSON("/accounts/"+strconv.FormatInt(support.ID, 10)+"/trainers", map[string]any{"trainer_ids": []string{}}).AssertNoContent()
	client.ActingAs(&support).Get(twoDay).AssertNotFound()
	client.ActingAs(&admin).PutJSON("/accounts/"+strconv.FormatInt(support.ID, 10)+"/trainers", map[string]any{"trainer_ids": []string{"missing"}}).AssertUnprocessable()
}

func TestBookingFlowProtectsExistingReservationsAndStudentOwnership(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
	trainer := client.Create(factories.Trainer)
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	learner := client.Create(factories.User, func(user *models.User) { user.Role = models.StudentRole; user.StudentID = &student.ID })
	stranger := client.Create(factories.User, func(user *models.User) { user.Role = models.StudentRole; user.StudentID = &other.ID })
	base := "/trainers/" + trainer.ID + "/schedule/2099-01-01"
	staff := client.ActingAs(&admin)
	staff.PostJSON(base, dayInput()).AssertCreated()
	staff.GetJSON(base+"/availability?service_id=esteira").AssertOK().AssertJSONPath("0.start", "09:00")
	staff.PostJSON(base, dayInput()).AssertConflict()
	staff.Get(base).AssertOK().AssertInertia("Schedules/Show")
	studentClient := client.ActingAs(&learner)
	studentClient.PostJSON(base+"/bookings", map[string]any{"student_id": other.ID, "service_id": "esteira", "start": "09:00"}).AssertUnprocessable()
	studentClient.PostJSON(base+"/bookings", map[string]any{"service_id": "esteira", "start": "09:00"}).AssertCreated().AssertJSONPath("student_id", student.ID)
	studentClient.GetJSON(base+"/availability?service_id=musculacao").AssertOK().AssertJSONPath("0.start", "09:45")
	studentClient.Get(base).AssertOK().AssertProp("bookings", []models.Booking{})
	studentClient.PostJSON(base+"/bookings", map[string]any{"service_id": "musculacao", "start": "09:15"}).AssertConflict()
	studentClient.PostJSON(base+"/bookings", map[string]any{"service_id": "esteira", "start": "09:46"}).AssertConflict()
	changed := dayInput()
	changed["start"] = "10:00"
	staff.PutJSON(base, changed).AssertConflict()
	client.AssertDatabaseHas("schedule_days", db.Values{"trainer_id": trainer.ID, "start_minute": 540})
	changed = dayInput()
	changed["end"] = "18:00"
	staff.PutJSON(base, changed).AssertOK()
	booking, err := model.Query[models.Booking]().WhereEq("student_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&stranger).DeleteJSON("/me/bookings/" + booking.ID).AssertNotFound()
	studentClient.Get("/me/bookings").AssertOK().AssertInertia("Bookings/Index")
	studentClient.DeleteJSON("/me/bookings/" + booking.ID).AssertNoContent()
	client.AssertDatabaseMissing("bookings", db.Values{"id": booking.ID})
	client.ActingAs(&stranger).PostJSON(base+"/bookings", map[string]any{"service_id": "esteira", "start": "09:00"}).AssertCreated()
	staff.PostJSON(base+"/bookings", map[string]any{"student_id": student.ID, "service_id": "musculacao", "start": "09:45"}).AssertCreated()
}

func TestQuotaAndCancellationDeadline(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_TIMEZONE": "America/Sao_Paulo"}))
	trainer := client.Create(factories.Trainer)
	student := client.Create(factories.Student)
	learner := client.Create(factories.User, func(user *models.User) { user.Role = models.StudentRole; user.StudentID = &student.ID })
	day := client.Create(factories.ScheduleDay, func(day *models.ScheduleDay) { day.TrainerID = trainer.ID })
	offering := client.Create(factories.Offering, func(o *models.Offering) { o.ScheduleDayID = day.ID; o.Quantity = 1 })
	booking := client.Create(factories.Booking, func(b *models.Booking) {
		b.ScheduleDayID = day.ID
		b.OfferingID = offering.ID
		b.StudentID = student.ID
	})
	base := "/trainers/" + trainer.ID + "/schedule/2099-01-01"
	client.ActingAs(&learner).PostJSON(base+"/bookings", map[string]any{"service_id": "musculacao", "start": "10:00"}).AssertConflict()
	client.TravelTo(time.Date(2099, 1, 1, 12, 0, 0, 0, time.UTC)).ActingAs(&learner).DeleteJSON("/me/bookings/" + booking.ID).AssertConflict()
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID})
	client.TravelTo(time.Date(2099, 1, 1, 11, 59, 59, 0, time.UTC)).ActingAs(&learner).DeleteJSON("/me/bookings/" + booking.ID).AssertNoContent()
}

func TestStudentValidationAndDuplicateTrainer(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(user *models.User) { user.Role = models.Administrator })
	staff := client.ActingAs(&admin)
	staff.PostJSON("/students", map[string]any{}).AssertUnprocessable()
	input := studentInput("invalid")
	input["birth_date"] = "2999-01-01"
	staff.PostJSON("/students", input).AssertUnprocessable()
	input = studentInput("invalid")
	input["weight_grams"] = 0
	staff.PostJSON("/students", input).AssertUnprocessable()
	staff.PostJSON("/trainers", map[string]any{"name": "Ana", "email": "ana@example.com"}).AssertCreated()
	staff.PostJSON("/trainers", map[string]any{"name": "Outra Ana", "email": "ana@example.com"}).AssertUnprocessable()
	staff.Get("/students").AssertOK().AssertInertia("Students/Index")
	staff.Get("/trainers").AssertOK().AssertInertia("Trainers/Index")
}

func TestAdministratorBootstrapCommand(t *testing.T) {
	client := tests.New(t)
	client.Command("app:admin --username=admin --email=admin@example.com --name=Administrador", laraveltest.Answer("Senha (mínimo de 15 caracteres)", "a long admin password")).
		AssertSuccessful().AssertOutputContains("Administrador criado").AssertOutputMissing("a long admin password")
	client.AssertDatabaseHas("users", db.Values{"username": "admin", "role": models.Administrator})
}

func studentInput(id string) map[string]any {
	return map[string]any{"id": id, "name": "Ana", "email": id + "@example.com", "phone": "11999999999", "sex": "feminino", "birth_date": "2000-02-29", "weight_grams": 65500, "height_millimeters": 1700, "notes": "Cadastro inicial"}
}

func dayInput() map[string]any {
	return map[string]any{"start": "09:00", "end": "19:00", "services": []map[string]any{{"service_id": "esteira", "duration_minutes": 45, "quantity": 4}, {"service_id": "musculacao", "duration_minutes": 45, "quantity": 2}}}
}
