package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		Role:            models.RoleStudent,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
}

func Teacher(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleTeacher
}

func Staff(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleStaff
}

func Intern(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleIntern
}
