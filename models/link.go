package models

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/str"
)

var ReservedSlugs = []string{"links", "up", "build", "storage"}

type Link struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Clicks      []Click `json:"clicks,omitzero" model:"has_many"`
	ClicksCount *int    `json:"clicks_count,omitzero" model:"count"`
}

type LinkItem struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	URL         string    `json:"url"`
	ShortURL    string    `json:"short_url"`
	ClicksCount int       `json:"clicks_count"`
	CreatedAt   time.Time `json:"created_at"`
}

func GenerateUniqueSlug(ctx context.Context) (string, error) {
	for {
		slug := strings.ToLower(str.Random(6))
		if slices.Contains(ReservedSlugs, slug) {
			continue
		}

		taken, err := model.Query[Link]().WhereEq("slug", slug).Exists(ctx)
		if err != nil {
			return "", err
		}

		if !taken {
			return slug, nil
		}
	}
}

func (l Link) ShortURL(ctx context.Context) string {
	return strings.TrimRight(config.From(ctx).App.URL, "/") + "/" + l.Slug
}

func (l Link) Item(ctx context.Context, clicksCount int) LinkItem {
	return LinkItem{
		ID:          l.ID,
		Slug:        l.Slug,
		URL:         l.URL,
		ShortURL:    l.ShortURL(ctx),
		ClicksCount: clicksCount,
		CreatedAt:   l.CreatedAt,
	}
}
