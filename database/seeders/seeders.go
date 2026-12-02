package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	links, err := factories.Link.CreateMany(ctx, 15)
	if err != nil {
		return err
	}

	for _, link := range links {
		if _, err := factories.Click.For("link", link).CreateMany(ctx, int(link.ID*17%41)); err != nil {
			return err
		}
	}

	return nil
}
