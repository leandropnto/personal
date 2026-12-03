package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	accounts, err := model.Query[models.User]().OrderBy("username").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	links, err := model.Query[models.SupportTrainer]().OrderBy("trainer_id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	trainers, err := model.Query[models.Trainer]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(map[string]any{"accounts": accounts, "links": links})
	}
	return inertia.Render("Accounts/Index", inertia.Props{"accounts": accounts, "links": links, "trainers": trainers})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	trainers, err := model.Query[models.Trainer]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	students, err := model.Query[models.Student]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Accounts/Create", inertia.Props{"trainers": trainers, "students": students})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.AccountInput]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := actions.CreateAccount(r, form)
	if err != nil {
		return handlers.Fail(r, err)
	}
	if r.WantsJSON() {
		return web.JSON(user).WithStatus(201)
	}
	inertia.Flash(r, "success", "Conta de acesso criada.")
	return web.Redirect("/accounts")
}

type LinksInput struct {
	TrainerIDs []string `json:"trainer_ids"`
}

func (f *LinksInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TrainerIDs, rule.Present, rule.Max(100), rule.Each(rule.Required, rule.Distinct, model.Exists[models.Trainer]())))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "account")
	if err != nil {
		return web.Fail(err)
	}
	if user.Role != models.Support {
		return web.Abort(404)
	}
	form, err := r.Validate[LinksInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReplaceSupportLinks(r, &user, form.TrainerIDs); err != nil {
		return handlers.Fail(r, err)
	}
	if r.WantsJSON() {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Vínculos do apoio atualizados.")
	return web.Redirect("/accounts")
}
