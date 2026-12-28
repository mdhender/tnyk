package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	RoleAdministrator Role = "administrator"
	RoleGamemaster    Role = "gamemaster"
	RolePlayer        Role = "player"
)

// Roles are independent of each other, so a gamemaster may also be a player...
type Roles struct {
	IsAdministrator bool `json:"is_administrator"`
	IsGamemaster    bool `json:"is_gamemaster"`
	IsPlayer        bool `json:"is_player"`
}

func (r Roles) IsEmpty() bool {
	return !r.IsAdministrator && !r.IsGamemaster && !r.IsPlayer
}

func (r Roles) List() []Role {
	var roles []Role
	if r.IsAdministrator {
		roles = append(roles, RoleAdministrator)
	}
	if r.IsGamemaster {
		roles = append(roles, RoleGamemaster)
	}
	if r.IsPlayer {
		roles = append(roles, RolePlayer)
	}

	return roles
}

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	IsAdministrator bool       `json:"is_administrator"`
	IsGamemaster    bool       `json:"is_gamemaster"`
	IsPlayer        bool       `json:"is_player"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) Roles() Roles {
	if u == nil {
		return Roles{}
	}

	return Roles{IsAdministrator: u.IsAdministrator, IsGamemaster: u.IsGamemaster, IsPlayer: u.IsPlayer}
}

func (u *User) SetRoles(roles Roles) {
	u.IsAdministrator = roles.IsAdministrator
	u.IsGamemaster = roles.IsGamemaster
	u.IsPlayer = roles.IsPlayer
}

func ManageApp() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdministrator)
	}
}

func ManageGames() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsGamemaster)
	}
}

func PlayGames() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsPlayer)
	}
}

func ImpersonateUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdministrator {
			return auth.Deny("Only administrators can impersonate users.")
		}
		if target.IsAdministrator {
			return auth.Deny("Administrators cannot be impersonated.")
		}

		return nil
	}
}
