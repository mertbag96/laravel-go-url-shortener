# Laravel Go URL Shortener

A small URL shortener with click stats, built with **Laravel for Go**, Inertia and React.

It is one of three identical apps used to compare Laravel's flavors:

- [laravel-php-url-shortener](https://github.com/mertbag96/laravel-php-url-shortener)
- [laravel-rust-url-shortener](https://github.com/mertbag96/laravel-rust-url-shortener)
- [laravel-go-url-shortener](https://github.com/mertbag96/laravel-go-url-shortener) (this repo)

All three follow the same [SPEC.md](SPEC.md): routes, validation, database schema
and Inertia props. The React pages are shared unchanged between them.

## Benchmark

The three apps are load-tested against each other in [laravel-url-shortener-benchmark](https://github.com/mertbag96/laravel-url-shortener-benchmark): 7 server setups, 7 endpoints, a concurrency sweep and 3 repeats of every run.

On the redirect endpoint at 50 connections, this app handled about 10,200 requests per second, against about 11,900 for Rust, 3,900 for PHP on Laravel Octane with FrankenPHP and 730 for PHP on PHP-FPM. See the [interactive results page](https://claude.ai/artifact/B6Em3W2h2mYwP66ZP3J5gC) for charts, and that repo for the full results and how they were measured.

## Features

- Shorten a URL with a custom or random slug
- Edit and delete links
- `/{slug}` redirects and records each click (referrer host and user agent)
- Per-link stats: total clicks, clicks per day for the last 7 days, top referrers

## Stack

Laravel for Go 0.1 (beta) · Go 1.27 · Inertia 3 · React 19 · TypeScript · Tailwind CSS 4 · SQLite

## Setup

Requires Go 1.27+, Node.js and the [Laravel CLI](https://laravel.com/go/docs/installation).

```bash
laravel key:generate   # creates .env from .env.example
npm install
laravel migrate
laravel db:seed   # optional: 15 sample links with clicks
laravel dev
```

The app runs at `http://localhost:8002` (`SERVER_PORT` in `.env`).

For a production-like run, as used for benchmarks:

```bash
npm run build
go build -o app .
./app
```

## Checks

```bash
gofmt -l .
go vet ./...
go test ./...
npm run types:check
npm run check
```
