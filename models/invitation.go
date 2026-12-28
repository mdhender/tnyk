package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/model"
)

type Invitation struct {
	model.Model

	ID              int64      `json:"id"`
	Email           string     `json:"email"`
	IsAdministrator bool       `json:"is_administrator"`
	IsGamemaster    bool       `json:"is_gamemaster"`
	IsPlayer        bool       `json:"is_player"`
	TokenHash       string     `json:"-"`
	InvitedBy       int64      `json:"invited_by"`
	ExpiresAt       time.Time  `json:"expires_at"`
	AcceptedAt      *time.Time `json:"accepted_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Inviter *User `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

func (i *Invitation) Roles() Roles {
	return Roles{IsAdministrator: i.IsAdministrator, IsGamemaster: i.IsGamemaster, IsPlayer: i.IsPlayer}
}

func (i *Invitation) IsPending(now time.Time) bool {
	return i.AcceptedAt == nil && i.ExpiresAt.After(now)
}

func GenerateInvitationToken() (raw string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}

	raw = hex.EncodeToString(buf)

	return raw, HashInvitationToken(raw), nil
}

func HashInvitationToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))

	return hex.EncodeToString(sum[:])
}
