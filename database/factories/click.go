package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Click = factory.New(func(fake *factory.Faker) models.Click {
	var referrerHost *string
	if fake.Boolean(70) {
		referrerHost = new(fake.Pick("google.com", "x.com", "news.ycombinator.com", "reddit.com", "github.com"))
	}

	return models.Click{
		ReferrerHost: referrerHost,
		UserAgent:    new("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"),
		CreatedAt:    fake.Past(6 * 24 * time.Hour),
	}
}).For("link", Link)
