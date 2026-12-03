package dashboard

import (
	"app/services"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{"today": date.Of(date.Now(r).In(services.From(r).Location))})
}
