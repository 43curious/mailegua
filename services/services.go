package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Timezone *time.Location
}

func New(env *config.Env, app *laravel.App) Services {
	timezone, err := time.LoadLocation(env.String("APP_TIMEZONE", "Europe/Madrid"))
	if err != nil {
		timezone = time.UTC
	}

	return Services{Timezone: timezone}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
