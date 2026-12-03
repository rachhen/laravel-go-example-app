package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Membership = factory.New(func(*factory.Faker) models.Membership {
	return models.Membership{Role: models.RoleMember}
})

func Owner(_ *factory.Faker, membership *models.Membership) {
	membership.Role = models.RoleOwner
}

func Admin(_ *factory.Faker, membership *models.Membership) {
	membership.Role = models.RoleAdmin
}
