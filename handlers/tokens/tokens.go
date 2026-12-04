package tokens

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/jwt"
)

const lifetime = 24 * time.Hour

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().Where("email", "=", input.Email).First(r)
	if err != nil || !hash.Check(input.Password, user.Password) {
		return web.Abort(http.StatusUnauthorized)
	}

	token, err := jwt.Sign(services.From(r).JWTSecret, jwt.Claims{
		Sub: user.ID,
		Exp: date.Now(r).Add(lifetime).Unix(),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"token":      token,
		"token_type": "Bearer",
		"expires_in": int(lifetime.Seconds()),
	})
}

// User is the request guard for bearer tokens: verify the signature, then load the user.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	claims, err := jwt.Verify(services.From(r).JWTSecret, token, date.Now(r))
	if err != nil {
		return nil, nil
	}

	// Look the user up like the PHP and Rust guards do, so all three stacks pay the same query per request.
	user, err := model.Query[models.User]().Where("id", "=", claims.Sub).First(r)
	if err != nil {
		return nil, nil
	}

	return &user, nil
}
