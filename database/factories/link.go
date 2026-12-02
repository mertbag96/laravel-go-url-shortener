package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Link = factory.New(func(fake *factory.Faker) models.Link {
	return models.Link{
		Slug: strings.ToLower(fake.Unique().Alphanumeric(6)),
		URL:  fake.URL(),
	}
})
