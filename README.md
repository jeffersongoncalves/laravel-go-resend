![Laravel Go Resend](banners/laravel-go-resend.png)

# Laravel Go Resend

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-resend?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-resend/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-resend/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-resend/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-resend?style=flat-square)](LICENSE.md)

[Resend](https://resend.com/docs/api-reference/introduction) API client for [Laravel for Go](https://go.laravel.com): emails and batch sends, domains, API keys, audiences and contacts, segments, broadcasts, templates and webhooks.

Go port of [jeffersongoncalves/laravel-resend](https://github.com/jeffersongoncalves/laravel-resend).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-resend
```

```go
import resend "github.com/jeffersongoncalves/laravel-go-resend"

laravel.Options{
	Packages: []laravel.Package{resend.New()},
}
```

| Env | Default | |
|---|---|---|
| `RESEND_API_KEY` | | API key, sent as a bearer token |
| `RESEND_BASE_URL` | `https://api.resend.com` | |

## Usage

```go
r := resend.From(ctx)

email, err := r.SendEmail(ctx, map[string]any{
	"from": "Acme <hi@acme.com>", "to": []string{"ann@example.com"},
	"subject": "Welcome", "html": "<p>Hi Ann</p>",
}) // email["id"]
r.SendBatch(ctx, []map[string]any{ /* up to 100 */ })
r.Emails(ctx, 10) // 0 = API default limit
r.CancelEmail(ctx, "em_1")

r.CreateDomain(ctx, "acme.com", "eu-west-1")
r.CreateAPIKey(ctx, "ci", "sending_access", "")
r.CreateContact(ctx, "aud_1", "ann@example.com", resend.Contact{FirstName: "Ann"})

r.CreateBroadcast(ctx, "seg_1", "hi@acme.com", "News", map[string]any{"html": "<p>News</p>"})
r.SendBroadcast(ctx, "bc_1", "in 1 hour") // "" sends now
r.CreateTemplate(ctx, "welcome", "<p>Hi {{{NAME}}}</p>", nil)
r.Templates(ctx, 20, "", "")
r.CreateWebhook(ctx, "https://acme.com/hooks/resend", nil) // sent, delivered, bounced
```

Errors come back as `error`: `*APIError` with Resend's message, status and body, or the HTTP error. `resend.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
