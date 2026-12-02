package links

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const slugTaken = "This slug is already taken."

type StoreLink struct {
	URL  string  `json:"url"`
	Slug *string `json:"slug"`
}

func (f *StoreLink) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.Max(2048), rule.URL),
		rule.Field(&f.Slug, slugRules(model.Unique[models.Link]("slug").Message(slugTaken))...),
	)
}

type UpdateLink struct {
	URL  string `json:"url"`
	Slug string `json:"slug"`
}

func (f *UpdateLink) Rules(r *web.Request) (validation.Rules, error) {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.Max(2048), rule.URL),
		rule.Field(&f.Slug, append([]validation.Rule{rule.Required}, slugRules(model.Unique[models.Link]("slug").Ignore(link).Message(slugTaken))...)...),
	), nil
}

type paginatedLinks struct {
	Data        []models.LinkItem `json:"data"`
	CurrentPage int               `json:"current_page"`
	LastPage    int               `json:"last_page"`
	PerPage     int               `json:"per_page"`
	Total       int               `json:"total"`
}

type editableLink struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	URL      string `json:"url"`
	ShortURL string `json:"short_url"`
}

func Index(r *web.Request) *web.Response {
	links, err := model.Query[models.Link]().
		WithCount("clicks").
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	data := make([]models.LinkItem, 0, len(links.Items()))
	for _, link := range links.Items() {
		data = append(data, link.Item(r, *link.ClicksCount))
	}

	return inertia.Render("links/index", inertia.Props{
		"links": paginatedLinks{
			Data:        data,
			CurrentPage: links.CurrentPage(),
			LastPage:    links.LastPage(),
			PerPage:     links.PerPage(),
			Total:       links.Total(),
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreLink]()
	if err != nil {
		return web.Fail(err)
	}

	slug := ""
	if form.Slug != nil {
		slug = *form.Slug
	} else if slug, err = models.GenerateUniqueSlug(r); err != nil {
		return web.Fail(err)
	}

	link := models.Link{Slug: slug, URL: form.URL}
	if err := model.Create(r, &link); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Short link created.")

	return web.Redirect("/")
}

func Edit(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("links/edit", inertia.Props{
		"link": editableLink{ID: link.ID, Slug: link.Slug, URL: link.URL, ShortURL: link.ShortURL(r)},
	})
}

func Update(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateLink]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &link, db.Values{"url": form.URL, "slug": form.Slug}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Short link updated.")

	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Short link deleted.")

	return web.Redirect("/")
}

func slugRules(unique validation.Rule) []validation.Rule {
	return []validation.Rule{
		rule.Min(3),
		rule.Max(32),
		rule.Regex(`^[a-z0-9-]+$`).Message("The slug may only contain lowercase letters, numbers and dashes."),
		rule.NotIn(models.ReservedSlugs...).Message("This slug is reserved."),
		unique,
	}
}
