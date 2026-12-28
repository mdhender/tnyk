package adminusers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type UpdateRoles struct {
	models.Roles
}

func (UpdateRoles) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageApp())
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageApp()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().OrderBy("email").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Users/Index", inertia.Props{"users": users})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateRoles]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if form.IsEmpty() {
		return web.Invalid("roles", "Select at least one role.")
	}
	if target.ID == models.CurrentUser(r).ID && !form.IsAdministrator {
		return web.Invalid("roles", "You cannot remove your own administrator role.")
	}

	target.SetRoles(form.Roles)
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Roles updated for "+target.Name+".")

	return web.RedirectRoute("admin.users.index")
}
