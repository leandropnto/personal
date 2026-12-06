package trainers

import (
	"net/url"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers"
	"app/models"
)

type Input struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Email       string      `json:"email"`
	Phone       *string     `json:"phone"`
	Photo       *web.Upload `json:"photo"`
	RemovePhoto bool        `json:"remove_photo"`
	trainer     *models.Trainer
}

func (f *Input) Rules() validation.Rules {
	unique := model.Unique[models.Trainer]()
	if f.trainer != nil {
		unique = unique.Ignore(f.trainer.ID)
	}
	return validation.For(f,
		rule.Field(&f.ID, rule.Max(255)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), unique),
		rule.Field(&f.Phone, rule.Max(255)),
		rule.Field(&f.Photo, rule.Image, rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(2048)),
	)
}

func Index(r *web.Request) *web.Response {
	trainers, err := models.VisibleTrainers(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(trainers)
	}
	return inertia.Render("Trainers/Index", inertia.Props{"trainers": trainers})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Trainers/Form", inertia.Props{"trainer": nil})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewTrainer(r, r.PathValue("trainer"))); err != nil {
		return web.Fail(err)
	}
	trainer, err := model.FromRoute[models.Trainer](r, "trainer")
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		if err := trainer.LoadPhotoURL(r); err != nil {
			return web.Fail(err)
		}
		return web.JSON(trainer)
	}
	return web.Redirect("/schedule?trainer=" + url.QueryEscape(trainer.ID))
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ID == "" {
		form.ID = uuid.NewString()
	}
	trainer := models.Trainer{ID: form.ID, Name: form.Name, Email: form.Email, Phone: form.Phone}
	trainer, err = actions.CreateTrainer(r, trainer, form.Photo)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "ID ou e-mail já cadastrado.")
		}
		return web.Fail(err)
	}
	if r.WantsJSON() {
		if err := trainer.LoadPhotoURL(r); err != nil {
			return web.Fail(err)
		}
		return web.JSON(trainer).WithStatus(201)
	}
	inertia.Flash(r, "success", "Treinador cadastrado.")
	return web.Redirect("/trainers")
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	trainer, err := model.FromRoute[models.Trainer](r, "trainer")
	if err != nil {
		return web.Fail(err)
	}
	if err := trainer.LoadPhotoURL(r); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Trainers/Form", inertia.Props{"trainer": trainer})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	trainer, err := model.FromRoute[models.Trainer](r, "trainer")
	if err != nil {
		return web.Fail(err)
	}
	form := Input{trainer: &trainer}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	trainer.Name, trainer.Email, trainer.Phone = form.Name, form.Email, form.Phone
	trainer, err = actions.UpdateTrainer(r, trainer, form.Photo, form.RemovePhoto)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "E-mail já cadastrado.")
		}
		return handlers.Fail(r, err)
	}
	if r.WantsJSON() {
		if err := trainer.LoadPhotoURL(r); err != nil {
			return web.Fail(err)
		}
		return web.JSON(trainer)
	}
	inertia.Flash(r, "success", "Treinador atualizado.")
	return web.Redirect("/trainers")
}
