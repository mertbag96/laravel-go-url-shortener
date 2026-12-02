package feature_test

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func at(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}

	return t
}

func TestIndexListsLinksNewestFirstWithClickCounts(t *testing.T) {
	client := tests.New(t)
	cfg := config.From(client.Context())

	older := client.Create(factories.Link, func(l *models.Link) { l.CreatedAt = at("2026-12-01T10:00:00Z") })
	newer := client.Create(factories.Link, func(l *models.Link) { l.CreatedAt = at("2026-12-02T10:00:00Z") })
	client.CreateMany(3, factories.Click.For("link", newer))

	client.Get("/").
		AssertOK().
		AssertInertia("links/index").
		AssertProp("name", cfg.App.Name).
		AssertProp("links.data.0.id", newer.ID).
		AssertProp("links.data.0.clicks_count", 3).
		AssertProp("links.data.0.short_url", cfg.App.URL+"/"+newer.Slug).
		AssertProp("links.data.1.id", older.ID).
		AssertPropMissing("links.data.2").
		AssertProp("links.current_page", 1).
		AssertProp("links.last_page", 1).
		AssertProp("links.per_page", 10).
		AssertProp("links.total", 2)
}

func TestIndexPaginatesBy10(t *testing.T) {
	client := tests.New(t)

	client.CreateMany(12, factories.Link)

	client.Get("/?page=2").
		AssertInertia("links/index").
		AssertPropMissing("links.data.2").
		AssertProp("links.current_page", 2).
		AssertProp("links.last_page", 2).
		AssertProp("links.total", 12)
}

func TestALinkCanBeCreatedWithACustomSlug(t *testing.T) {
	client := tests.New(t)

	client.Post("/links", url.Values{"url": {"https://laravel.com/docs"}, "slug": {"  My-Docs "}}).
		AssertRedirect("/").
		AssertInertia("links/index").
		AssertFlash("success", "Short link created.")

	client.AssertDatabaseHas("links", db.Values{"slug": "my-docs", "url": "https://laravel.com/docs"})
	client.AssertDatabaseCount("links", 1)
}

func TestARandom6CharacterSlugIsGeneratedWhenNoneIsGiven(t *testing.T) {
	client := tests.New(t)

	client.Post("/links", url.Values{"url": {"https://laravel.com"}, "slug": {""}}).AssertRedirect("/")

	link, err := model.Query[models.Link]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !regexp.MustCompile(`^[a-z0-9]{6}$`).MatchString(link.Slug) {
		t.Fatalf("slug %q is not 6 lowercase letters and digits", link.Slug)
	}
}

func TestStoreValidatesTheURL(t *testing.T) {
	client := tests.New(t)

	for _, value := range []string{"", "not a url", "ftp://example.com/file", "https://example.com/" + strings.Repeat("a", 2048)} {
		client.From("/").Post("/links", url.Values{"url": {value}}).AssertRedirectBackWithErrors("url")
	}

	client.AssertDatabaseEmpty("links")
}

func TestStoreValidatesTheSlug(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Link, func(l *models.Link) { l.Slug = "taken" })

	for _, slug := range []string{"ab", strings.Repeat("a", 33), "hello_world", "links", "taken", "TAKEN"} {
		client.From("/").
			Post("/links", url.Values{"url": {"https://example.com"}, "slug": {slug}}).
			AssertRedirectBackWithErrors("slug")
	}

	client.AssertDatabaseCount("links", 1)
}

func TestEditShowsTheLink(t *testing.T) {
	client := tests.New(t)
	cfg := config.From(client.Context())

	link := client.Create(factories.Link)

	client.Get(fmt.Sprintf("/links/%d/edit", link.ID)).
		AssertOK().
		AssertInertia("links/edit").
		AssertProp("link", map[string]any{
			"id":        link.ID,
			"slug":      link.Slug,
			"url":       link.URL,
			"short_url": cfg.App.URL + "/" + link.Slug,
		})
}

func TestALinkCanBeUpdated(t *testing.T) {
	client := tests.New(t)

	link := client.Create(factories.Link, func(l *models.Link) { l.Slug = "old-slug" })

	client.Put(fmt.Sprintf("/links/%d", link.ID), url.Values{"url": {"https://example.com/new"}, "slug": {"New-Slug"}}).
		AssertRedirect("/").
		AssertFlash("success", "Short link updated.")

	client.AssertDatabaseHas("links", db.Values{"id": link.ID, "slug": "new-slug", "url": "https://example.com/new"})
}

func TestALinkCanKeepItsOwnSlugWhenUpdated(t *testing.T) {
	client := tests.New(t)

	link := client.Create(factories.Link, func(l *models.Link) { l.Slug = "same" })

	client.From(fmt.Sprintf("/links/%d/edit", link.ID)).
		Put(fmt.Sprintf("/links/%d", link.ID), url.Values{"url": {"https://example.com/changed"}, "slug": {"same"}}).
		AssertRedirect("/")
}

func TestUpdateRequiresASlugThatIsNotUsedByAnotherLink(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Link, func(l *models.Link) { l.Slug = "taken" })
	link := client.Create(factories.Link)

	for _, slug := range []string{"", "taken"} {
		client.From(fmt.Sprintf("/links/%d/edit", link.ID)).
			Put(fmt.Sprintf("/links/%d", link.ID), url.Values{"url": {"https://example.com"}, "slug": {slug}}).
			AssertRedirectBackWithErrors("slug")
	}
}

func TestALinkAndItsClicksCanBeDeleted(t *testing.T) {
	client := tests.New(t)

	link := client.Create(factories.Link)
	client.CreateMany(2, factories.Click.For("link", link))

	client.Delete(fmt.Sprintf("/links/%d", link.ID)).
		AssertRedirect("/").
		AssertFlash("success", "Short link deleted.")

	client.AssertDatabaseEmpty("links")
	client.AssertDatabaseEmpty("clicks")
}

func TestStatsShowsZeroFilledDailyClicksAndTopReferrers(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(at("2026-12-03T12:00:00Z"))

	link := client.Create(factories.Link)
	click := func(createdAt string, host *string) {
		client.Create(factories.Click.For("link", link), func(c *models.Click) {
			c.CreatedAt = at(createdAt)
			c.ReferrerHost = host
		})
	}
	click("2026-12-03T09:00:00Z", new("google.com"))
	click("2026-12-03T10:00:00Z", new("google.com"))
	click("2026-12-03T11:00:00Z", new("google.com"))
	click("2026-11-28T23:59:59Z", nil)
	click("2026-11-28T00:00:00Z", nil)
	click("2026-11-20T10:00:00Z", new("x.com"))

	client.Get(fmt.Sprintf("/links/%d/stats", link.ID)).
		AssertOK().
		AssertInertia("links/stats").
		AssertProp("link.id", link.ID).
		AssertProp("link.clicks_count", 6).
		AssertProp("daily", []map[string]any{
			{"date": "2026-11-27", "clicks": 0},
			{"date": "2026-11-28", "clicks": 2},
			{"date": "2026-11-29", "clicks": 0},
			{"date": "2026-11-30", "clicks": 0},
			{"date": "2026-12-01", "clicks": 0},
			{"date": "2026-12-02", "clicks": 0},
			{"date": "2026-12-03", "clicks": 3},
		}).
		AssertProp("top_referrers", []map[string]any{
			{"host": "google.com", "clicks": 3},
			{"host": nil, "clicks": 2},
			{"host": "x.com", "clicks": 1},
		})
}

func TestUnknownLinksReturn404(t *testing.T) {
	client := tests.New(t)

	client.Get("/links/999/edit").AssertNotFound()
	client.Get("/links/999/stats").AssertNotFound()
	client.Put("/links/999", url.Values{"url": {"https://example.com"}, "slug": {"abc"}}).AssertNotFound()
	client.Delete("/links/999").AssertNotFound()
}
