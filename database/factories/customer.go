package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Customer = factory.New(func(fake *factory.Faker) models.Customer {
	return models.Customer{
		Name:  fake.Name(),
		Email: ptr(fake.Unique().Email()),
		Phone: ptr(fake.PhoneNumber()),
	}
}).For("workspace", Workspace)

func ptr[T any](value T) *T {
	return &value
}
