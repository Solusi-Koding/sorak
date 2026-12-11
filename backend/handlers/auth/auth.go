package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"sorak/models"
)

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Invalid("email", "Email atau kata sandi tidak valid.")
	}

	user := models.CurrentUser(r)
	return web.JSON(map[string]any{
		"user": user,
	})
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	return web.JSON(map[string]any{
		"user": user,
	})
}
