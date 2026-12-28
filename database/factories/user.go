package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		IsPlayer:        true,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Administrator(_ *factory.Faker, user *models.User) {
	user.SetRoles(models.Roles{IsAdministrator: true})
}

func Gamemaster(_ *factory.Faker, user *models.User) {
	user.SetRoles(models.Roles{IsGamemaster: true})
}

func GamemasterAndPlayer(_ *factory.Faker, user *models.User) {
	user.SetRoles(models.Roles{IsGamemaster: true, IsPlayer: true})
}
