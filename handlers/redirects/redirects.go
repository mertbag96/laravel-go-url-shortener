package redirects

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var (
	slugPattern       = regexp.MustCompile(`^[a-z0-9-]{3,32}$`)
	publicFilePattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*$`)
)

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	if !slugPattern.MatchString(slug) {
		return publicFile(slug)
	}

	link, err := model.Query[models.Link]().WhereEq("slug", slug).First(r)
	if err != nil {
		return web.Fail(err)
	}

	click := models.Click{
		LinkID:       link.ID,
		ReferrerHost: referrerHost(r.Header.Get("Referer")),
		UserAgent:    userAgent(r.Header.Get("User-Agent")),
		CreatedAt:    date.Now(r),
	}
	if err := model.Create(r, &click); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(link.URL)
}

// Matched routes win over public/, so top-level files such as favicon.ico land here...
func publicFile(name string) *web.Response {
	if !publicFilePattern.MatchString(name) {
		return web.Abort(http.StatusNotFound)
	}

	return web.File("public/" + name)
}

func referrerHost(referrer string) *string {
	parsed, err := url.Parse(referrer)
	if err != nil || parsed.Hostname() == "" {
		return nil
	}

	return new(strings.ToLower(parsed.Hostname()))
}

func userAgent(agent string) *string {
	if agent == "" {
		return nil
	}

	if runes := []rune(agent); len(runes) > 512 {
		agent = string(runes[:512])
	}

	return &agent
}
