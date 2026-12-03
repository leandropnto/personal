package sessions

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Username string `json:"username" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Username, rule.Required, rule.Max(128)), rule.Field(&f.Password, rule.Required))
}

func Create(r *web.Request) *web.Response { return inertia.Render("Auth/Login", inertia.Props{}) }

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	key := "login:" + strings.ToLower(form.Username) + "|" + r.IP()
	limit := rate.PerMinute(5)
	if _, err := rate.Check(r, key, limit); err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Username, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)
	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/login")
}
