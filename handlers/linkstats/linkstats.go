package linkstats

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type dailyClicks struct {
	Date   string `json:"date"`
	Clicks int64  `json:"clicks"`
}

type referrerClicks struct {
	Host   *string `json:"host"`
	Clicks int64   `json:"clicks"`
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	clicksCount, err := model.Query[models.Click]().WhereEq("link_id", link.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	daily, err := daily(r, link)
	if err != nil {
		return web.Fail(err)
	}

	topReferrers, err := topReferrers(r, link)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("links/stats", inertia.Props{
		"link":          link.Item(r, int(clicksCount)),
		"daily":         daily,
		"top_referrers": topReferrers,
	})
}

func daily(ctx context.Context, link models.Link) ([]dailyClicks, error) {
	now := date.Now(ctx).UTC()
	start := time.Date(now.Year(), now.Month(), now.Day()-6, 0, 0, 0, 0, time.UTC)

	type dayCount struct {
		Day    string
		Clicks int64
	}
	counts, err := db.Table("clicks").
		SelectRaw("date(created_at) as day").
		SelectRaw("count(*) as clicks").
		WhereEq("link_id", link.ID).
		WhereDate("created_at", ">=", start.Format(time.DateOnly)).
		GroupBy("day").
		Get[dayCount](ctx)
	if err != nil {
		return nil, err
	}

	days := make([]dailyClicks, 0, 7)
	for offset := range 7 {
		day := dailyClicks{Date: start.AddDate(0, 0, offset).Format(time.DateOnly)}
		for _, count := range counts {
			if count.Day == day.Date {
				day.Clicks = count.Clicks
			}
		}
		days = append(days, day)
	}

	return days, nil
}

func topReferrers(ctx context.Context, link models.Link) ([]referrerClicks, error) {
	return db.Table("clicks").
		Select("referrer_host as host").
		SelectRaw("count(*) as clicks").
		WhereEq("link_id", link.ID).
		GroupBy("referrer_host").
		OrderByRaw("count(*) desc").
		OrderBy("referrer_host").
		Limit(5).
		Get[referrerClicks](ctx)
}
