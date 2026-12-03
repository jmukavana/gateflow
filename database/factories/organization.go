package factories

import (
	"github.com/google/uuid"
	"go.laravel.com/factory"

	"app/models"
)

var Organization = factory.New(func(fake *factory.Faker) models.Organization {
	return models.Organization{
		UUID: uuid.New(),
		Name: fake.Company(),
		Slug: fake.Unique().Slug(),
	}
})
