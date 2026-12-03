package students

import (
	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Input struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	Phone             string    `json:"phone"`
	Sex               string    `json:"sex"`
	BirthDate         date.Date `json:"birth_date"`
	WeightGrams       int64     `json:"weight_grams"`
	HeightMillimeters int64     `json:"height_millimeters"`
	Notes             string    `json:"notes"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Max(255)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.Student]()),
		rule.Field(&f.Phone, rule.Required, rule.Max(255)),
		rule.Field(&f.Sex, rule.Required, rule.In("masculino", "feminino")),
		rule.Field(&f.BirthDate, rule.Required),
		rule.Field(&f.WeightGrams, rule.Required, rule.Min(1)),
		rule.Field(&f.HeightMillimeters, rule.Required, rule.Min(1)),
		rule.Field(&f.Notes, rule.Required, rule.Max(2048)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	students, err := model.Query[models.Student]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(students)
	}
	return inertia.Render("Students/Index", inertia.Props{"students": students})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Students/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	today := date.Of(date.Now(r).In(services.From(r).Location))
	if form.BirthDate.String() > today.String() || form.BirthDate.Year < 1 {
		return web.Invalid("birth_date", "Informe uma data de nascimento válida, até hoje.")
	}
	if form.ID == "" {
		form.ID = uuid.NewString()
	}
	student := models.Student{ID: form.ID, Name: form.Name, Email: form.Email, Phone: form.Phone, Sex: form.Sex, BirthDate: form.BirthDate, WeightGrams: form.WeightGrams, HeightMillimeters: form.HeightMillimeters, Notes: form.Notes}
	if err := model.Create(r, &student); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "ID ou e-mail já cadastrado.")
		}
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(student).WithStatus(201)
	}
	inertia.Flash(r, "success", "Aluno cadastrado.")
	return web.Redirect("/students")
}
