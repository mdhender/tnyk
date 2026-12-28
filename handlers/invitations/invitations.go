package invitations

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const lifetime = 7 * 24 * time.Hour

type NewInvitation struct {
	Email string `json:"email" transform:"lowercase"`
	models.Roles
}

func (NewInvitation) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageApp())
}

func (f *NewInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageApp()); err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().
		With("inviter").
		WhereNull("accepted_at").
		Latest("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Invitations/Index", inertia.Props{"invitations": invitations})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInvitation]()
	if err != nil {
		return web.Fail(err)
	}
	if form.IsEmpty() {
		return web.Invalid("roles", "Select at least one role.")
	}

	token, tokenHash, err := models.GenerateInvitationToken()
	if err != nil {
		return web.Fail(err)
	}

	inviter := models.CurrentUser(r)
	invitation := models.Invitation{
		Email:           form.Email,
		IsAdministrator: form.IsAdministrator,
		IsGamemaster:    form.IsGamemaster,
		IsPlayer:        form.IsPlayer,
		TokenHash:       tokenHash,
		InvitedBy:       inviter.ID,
		ExpiresAt:       date.Now(r).Add(lifetime),
	}
	if err := model.Create(r, &invitation); err != nil {
		return web.Fail(err)
	}

	err = mail.To(mail.Addr(invitation.Email)).Send(r, mails.UserInvitation{
		InviterName: inviter.Name,
		Roles:       invitation.Roles().List(),
		Token:       token,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation sent to "+invitation.Email+".")

	return web.RedirectRoute("admin.invitations.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageApp()); err != nil {
		return web.Fail(err)
	}

	invitation, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation revoked.")

	return web.RedirectRoute("admin.invitations.index")
}
