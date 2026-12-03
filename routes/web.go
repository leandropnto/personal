package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/availability"
	"app/handlers/bookings"
	"app/handlers/dashboard"
	"app/handlers/schedules"
	"app/handlers/sessions"
	"app/handlers/students"
	"app/handlers/trainers"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.Redirect("/dashboard")
		}
		return web.Redirect("/login")
	})
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy)
		route.Get("/trainers", trainers.Index)
		route.Get("/trainers/create", trainers.Create)
		route.Post("/trainers", trainers.Store)
		route.Get("/trainers/{trainer}/edit", trainers.Edit)
		route.Get("/trainers/{trainer}", trainers.Show)
		route.Put("/trainers/{trainer}", trainers.Update)
		route.Get("/students", students.Index)
		route.Get("/students/create", students.Create)
		route.Post("/students", students.Store)
		route.Get("/accounts", accounts.Index)
		route.Get("/accounts/create", accounts.Create)
		route.Post("/accounts", accounts.Store)
		route.Put("/accounts/{account}/trainers", accounts.Update)
		route.Get("/schedule", schedules.Index)
		route.Get("/trainers/{trainer}/schedule/{date}", schedules.Show)
		route.Post("/trainers/{trainer}/schedule/{date}", schedules.Store)
		route.Put("/trainers/{trainer}/schedule/{date}", schedules.Update)
		route.Get("/trainers/{trainer}/schedule/{date}/availability", availability.Index)
		route.Post("/trainers/{trainer}/schedule/{date}/bookings", bookings.Store)
		route.Get("/me/bookings", bookings.Index)
		route.Delete("/me/bookings/{booking}", bookings.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(404)
	})
}
