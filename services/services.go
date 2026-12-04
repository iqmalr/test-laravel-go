package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	JWTSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{JWTSecret: env.String("JWT_SECRET", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
