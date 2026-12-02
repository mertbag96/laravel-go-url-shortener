package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAShortLinkRedirectsAndRecordsAClick(t *testing.T) {
	client := tests.New(t)

	link := client.Create(factories.Link, func(l *models.Link) {
		l.Slug = "docs"
		l.URL = "https://laravel.com/docs"
	})

	client.WithoutRedirects().
		WithHeader("Referer", "https://News.YCombinator.com/item?id=1").
		WithHeader("User-Agent", "TestAgent/1.0").
		Get("/docs").
		AssertFound().
		AssertHeader("Location", "https://laravel.com/docs")

	client.AssertDatabaseCount("clicks", 1)
	client.AssertDatabaseHas("clicks", db.Values{
		"link_id":       link.ID,
		"referrer_host": "news.ycombinator.com",
		"user_agent":    "TestAgent/1.0",
	})
}

func TestMissingOrInvalidReferrersAreStoredAsNull(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Link, func(l *models.Link) { l.Slug = "docs" })

	client.WithoutRedirects().Get("/docs").AssertFound()
	client.WithoutRedirects().WithHeader("Referer", "").Get("/docs").AssertFound()
	client.WithoutRedirects().WithHeader("Referer", "not-a-url").Get("/docs").AssertFound()

	client.AssertDatabaseCount("clicks", 3)
	client.AssertDatabaseHas("clicks", db.Values{"referrer_host": nil})
	client.AssertDatabaseMissing("clicks", db.Values{"referrer_host": "not-a-url"})
}

func TestLongUserAgentsAreTruncatedTo512Characters(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Link, func(l *models.Link) { l.Slug = "docs" })

	client.WithoutRedirects().WithHeader("User-Agent", strings.Repeat("a", 600)).Get("/docs").AssertFound()

	click, err := model.Query[models.Click]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if click.UserAgent == nil || len(*click.UserAgent) != 512 {
		t.Fatalf("user agent was not truncated to 512 characters")
	}
}

func TestTheRedirectDoesNotStartASessionOrSetCookies(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Link, func(l *models.Link) { l.Slug = "docs" })

	client.WithoutRedirects().Get("/docs").AssertFound().AssertHeaderMissing("Set-Cookie")
}

func TestUnknownOrInvalidSlugsReturn404AndRecordNothing(t *testing.T) {
	client := tests.New(t)

	client.Get("/nope").AssertNotFound()
	client.Get("/ab").AssertNotFound()
	client.Get("/Has_Caps").AssertNotFound()

	client.AssertDatabaseEmpty("clicks")
}

func TestTopLevelPublicFilesAreStillServed(t *testing.T) {
	client := tests.New(t)

	client.Get("/favicon.ico").AssertOK()
	client.Get("/missing.txt").AssertNotFound()
}
