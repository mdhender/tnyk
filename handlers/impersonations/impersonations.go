package impersonations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const sessionKey = "impersonator_id"

func IsActive(r *web.Request) bool {
	return r.Session().Has(sessionKey)
}

func Impersonator(r *web.Request) (*models.User, error) {
	id, ok := r.Session().Value[int64](sessionKey)
	if !ok {
		return nil, nil
	}

	administrator, err := model.Find[models.User](r, id)
	if db.IsNotFound(err) || (err == nil && !administrator.IsAdministrator) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &administrator, nil
}

func Store(r *web.Request) *web.Response {
	if IsActive(r) {
		return web.Abortf(http.StatusForbidden, "Stop impersonating the current user first.")
	}

	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ImpersonateUser(&target)); err != nil {
		return web.Fail(err)
	}

	administrator := models.CurrentUser(r)

	if err := auth.Login(r, &target, false); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(sessionKey, administrator.ID)
	inertia.Flash(r, "toast", "Now impersonating "+target.Name+".")

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if !IsActive(r) {
		return web.Abort(http.StatusForbidden)
	}

	administrator, err := Impersonator(r)
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Forget(sessionKey)

	// The administrator's account was removed or demoted mid-impersonation...
	if administrator == nil {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}

		inertia.ClearHistory(r)

		return web.Redirect("/")
	}

	if err := auth.Login(r, administrator, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Stopped impersonating.")

	return web.RedirectRoute("admin.users.index")
}
