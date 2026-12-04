package auth

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/models"
	"app/services"
)

const (
	loginMaxAttempts = 10
	loginWindow      = 15 * time.Minute

	registerMaxAttempts = 10
	registerWindow      = 1 * time.Hour
)

type LoginInput struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type RegisterInput struct {
	Name             string `json:"name"`
	Email            string `json:"email" transform:"lowercase"`
	Password         string `json:"password"`
	OrganizationName string `json:"organization_name"`
}

func (f *RegisterInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(128)),
		rule.Field(&f.OrganizationName, rule.Max(255)),
	)
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginInput]()
	if err != nil {
		return web.Fail(err)
	}

	throttleKey := fmt.Sprintf("gf:auth:login:%s:%s", strings.ToLower(strings.TrimSpace(form.Email)), r.IP())
	if retryAfter, blocked := isThrottled(r, throttleKey, loginMaxAttempts); blocked {
		return web.Text("Too many login attempts. Please try again later.").
			WithStatus(http.StatusTooManyRequests).
			WithHeader("Retry-After", strconv.Itoa(retryAfter))
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		recordThrottleHit(r, throttleKey, loginWindow)
		return web.Fail(err)
	}

	clearThrottle(r, throttleKey)
	return web.RedirectRoute("organizations.index")
}

func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Register(r *web.Request) *web.Response {
	regKey := fmt.Sprintf("gf:auth:register:%s", r.IP())
	if retryAfter, blocked := isThrottled(r, regKey, registerMaxAttempts); blocked {
		return web.Text("Too many registration attempts. Please try again later.").
			WithStatus(http.StatusTooManyRequests).
			WithHeader("Retry-After", strconv.Itoa(retryAfter))
	}

	form, err := r.Validate[RegisterInput]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	recordThrottleHit(r, regKey, registerWindow)

	if form.OrganizationName != "" {
		org, err := actions.CreateOrganization(r, &user, form.OrganizationName, &user.Email, r.IP())
		if err != nil {
			return web.Fail(err)
		}
		middleware.SetActiveOrganization(r, org.ID)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("organizations.index")
}

func Logout(r *web.Request) *web.Response {
	middleware.ClearActiveOrganization(r)
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("login")
}

func isThrottled(ctx context.Context, key string, maxAttempts int64) (int, bool) {
	svcs := services.From(ctx)
	if svcs == nil || svcs.Redis == nil {
		return 0, false
	}
	cnt, err := svcs.Redis.Get(ctx, key).Int64()
	if err != nil || cnt < maxAttempts {
		return 0, false
	}
	ttl, err := svcs.Redis.TTL(ctx, key).Result()
	if err != nil || ttl < time.Second {
		return 60, true
	}
	return int(ttl.Seconds()), true
}

func recordThrottleHit(ctx context.Context, key string, window time.Duration) {
	svcs := services.From(ctx)
	if svcs == nil || svcs.Redis == nil {
		return
	}
	n, err := svcs.Redis.Incr(ctx, key).Result()
	if err == nil && n == 1 {
		_ = svcs.Redis.Expire(ctx, key, window).Err()
	}
}

func clearThrottle(ctx context.Context, key string) {
	svcs := services.From(ctx)
	if svcs == nil || svcs.Redis == nil {
		return
	}
	_ = svcs.Redis.Del(ctx, key).Err()
}
