package services

import (
	"context"
	"time"
	_ "time/tzdata"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct{ Location *time.Location }

func New(env *config.Env, app *laravel.App) Services {
	location := env.Value("APP_TIMEZONE", time.UTC, time.LoadLocation)
	return Services{Location: location}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
