// Package resend is a Resend API client for Laravel for Go: emails, batch sends, domains, API
// keys, audiences, contacts, segments, broadcasts, templates and webhooks.
package resend

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from RESEND_* env vars.
type Config struct {
	// APIKey (RESEND_API_KEY) is sent as a bearer token.
	APIKey string
	// BaseURL (RESEND_BASE_URL), default https://api.resend.com.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.resend.com"}
}

// APIError is a call Resend refused: its message (or name), the HTTP status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Contact is the contact fields; empty ones are not sent.
type Contact struct {
	FirstName, LastName string
	Unsubscribed        *bool
}

func (c Contact) body() map[string]any {
	body := map[string]any{}
	if c.FirstName != "" {
		body["first_name"] = c.FirstName
	}
	if c.LastName != "" {
		body["last_name"] = c.LastName
	}
	if c.Unsubscribed != nil {
		body["unsubscribed"] = *c.Unsubscribed
	}
	return body
}

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads RESEND_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("RESEND_API_KEY", "")
	cfg.BaseURL = env.String("RESEND_BASE_URL", cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Token(c.config.APIKey).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message, _ := data["message"].(string)
		if message == "" {
			message, _ = data["name"].(string)
		}
		if message == "" {
			message = fmt.Sprintf("Resend API error (HTTP %d).", res.Status)
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

// Get sends a GET to any path.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

// Post sends a POST with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

// Patch sends a PATCH with a JSON body.
func (c *Client) Patch(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPatch, path, nil, body)
}

// Delete sends a DELETE.
func (c *Client) Delete(ctx context.Context, path string) (map[string]any, error) {
	return c.send(ctx, http.MethodDelete, path, nil, nil)
}

// limit is the limit query param; 0 means the API default.
func limit(n int) url.Values {
	if n <= 0 {
		return nil
	}
	return url.Values{"limit": {strconv.Itoa(n)}}
}

// merged is attributes with required written over it.
func merged(attributes, required map[string]any) map[string]any {
	body := maps.Clone(attributes)
	if body == nil {
		body = map[string]any{}
	}
	maps.Copy(body, required)
	return body
}

// optional is a body of the pairs whose value is not empty.
func optional(pairs ...string) map[string]any {
	body := map[string]any{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			body[pairs[i]] = pairs[i+1]
		}
	}
	return body
}

// Emails

// SendEmail sends {"from", "to", "subject", "html"|"text", ...} as the API takes it.
func (c *Client) SendEmail(ctx context.Context, payload map[string]any) (map[string]any, error) {
	return c.Post(ctx, "/emails", payload)
}

// SendBatch sends up to 100 emails in one call.
func (c *Client) SendBatch(ctx context.Context, emails []map[string]any) (map[string]any, error) {
	return c.Post(ctx, "/emails/batch", emails)
}

func (c *Client) Emails(ctx context.Context, max int) (map[string]any, error) {
	return c.Get(ctx, "/emails", limit(max))
}

func (c *Client) Email(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/emails/"+id, nil)
}

// CancelEmail cancels a scheduled email.
func (c *Client) CancelEmail(ctx context.Context, id string) (map[string]any, error) {
	return c.Post(ctx, "/emails/"+id+"/cancel", map[string]any{})
}

// Domains

func (c *Client) Domains(ctx context.Context, max int) (map[string]any, error) {
	return c.Get(ctx, "/domains", limit(max))
}

func (c *Client) Domain(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/domains/"+id, nil)
}

// CreateDomain adds a domain; region (us-east-1, eu-west-1, ...) is omitted when empty.
func (c *Client) CreateDomain(ctx context.Context, name, region string) (map[string]any, error) {
	return c.Post(ctx, "/domains", optional("name", name, "region", region))
}

func (c *Client) VerifyDomain(ctx context.Context, id string) (map[string]any, error) {
	return c.Post(ctx, "/domains/"+id+"/verify", map[string]any{})
}

func (c *Client) DeleteDomain(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/domains/"+id)
}

// API keys

func (c *Client) APIKeys(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/api-keys", nil)
}

// CreateAPIKey creates a key; permission is full_access or sending_access (optionally limited to
// domainID). Empty values are not sent.
func (c *Client) CreateAPIKey(ctx context.Context, name, permission, domainID string) (map[string]any, error) {
	return c.Post(ctx, "/api-keys", optional("name", name, "permission", permission, "domain_id", domainID))
}

func (c *Client) DeleteAPIKey(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/api-keys/"+id)
}

// Audiences and contacts

func (c *Client) Audiences(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/audiences", nil)
}

func (c *Client) Audience(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/audiences/"+id, nil)
}

func (c *Client) CreateAudience(ctx context.Context, name string) (map[string]any, error) {
	return c.Post(ctx, "/audiences", map[string]any{"name": name})
}

func (c *Client) DeleteAudience(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/audiences/"+id)
}

func (c *Client) Contacts(ctx context.Context, audienceID string, max int) (map[string]any, error) {
	return c.Get(ctx, "/audiences/"+audienceID+"/contacts", limit(max))
}

func (c *Client) Contact(ctx context.Context, audienceID, id string) (map[string]any, error) {
	return c.Get(ctx, "/audiences/"+audienceID+"/contacts/"+id, nil)
}

func (c *Client) CreateContact(ctx context.Context, audienceID, email string, contact Contact) (map[string]any, error) {
	body := contact.body()
	body["email"] = email
	return c.Post(ctx, "/audiences/"+audienceID+"/contacts", body)
}

func (c *Client) UpdateContact(ctx context.Context, audienceID, id string, contact Contact) (map[string]any, error) {
	return c.Patch(ctx, "/audiences/"+audienceID+"/contacts/"+id, contact.body())
}

func (c *Client) DeleteContact(ctx context.Context, audienceID, id string) (map[string]any, error) {
	return c.Delete(ctx, "/audiences/"+audienceID+"/contacts/"+id)
}

// Segments

func (c *Client) Segments(ctx context.Context, max int) (map[string]any, error) {
	return c.Get(ctx, "/segments", limit(max))
}

func (c *Client) Segment(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/segments/"+id, nil)
}

func (c *Client) CreateSegment(ctx context.Context, name string) (map[string]any, error) {
	return c.Post(ctx, "/segments", map[string]any{"name": name})
}

func (c *Client) DeleteSegment(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/segments/"+id)
}

// Broadcasts

func (c *Client) Broadcasts(ctx context.Context, max int) (map[string]any, error) {
	return c.Get(ctx, "/broadcasts", limit(max))
}

func (c *Client) Broadcast(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/broadcasts/"+id, nil)
}

// CreateBroadcast creates a broadcast; attributes are html, text, name, reply_to, ...
func (c *Client) CreateBroadcast(ctx context.Context, segmentID, from, subject string, attributes map[string]any) (map[string]any, error) {
	return c.Post(ctx, "/broadcasts", merged(attributes, map[string]any{"segment_id": segmentID, "from": from, "subject": subject}))
}

// SendBroadcast sends now, or at scheduledAt (ISO 8601 or natural language like "in 1 hour").
func (c *Client) SendBroadcast(ctx context.Context, id, scheduledAt string) (map[string]any, error) {
	return c.Post(ctx, "/broadcasts/"+id+"/send", optional("scheduled_at", scheduledAt))
}

func (c *Client) DeleteBroadcast(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/broadcasts/"+id)
}

// Templates

// Templates lists templates, cursor-paged with after / before template ids (empty = unset).
func (c *Client) Templates(ctx context.Context, max int, after, before string) (map[string]any, error) {
	query := limit(max)
	if query == nil {
		query = url.Values{}
	}
	if after != "" {
		query.Set("after", after)
	}
	if before != "" {
		query.Set("before", before)
	}
	return c.Get(ctx, "/templates", query)
}

func (c *Client) Template(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/templates/"+id, nil)
}

func (c *Client) CreateTemplate(ctx context.Context, name, html string, attributes map[string]any) (map[string]any, error) {
	return c.Post(ctx, "/templates", merged(attributes, map[string]any{"name": name, "html": html}))
}

func (c *Client) UpdateTemplate(ctx context.Context, id string, attributes map[string]any) (map[string]any, error) {
	return c.Patch(ctx, "/templates/"+id, attributes)
}

func (c *Client) DeleteTemplate(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/templates/"+id)
}

func (c *Client) PublishTemplate(ctx context.Context, id string) (map[string]any, error) {
	return c.Post(ctx, "/templates/"+id+"/publish", map[string]any{})
}

func (c *Client) DuplicateTemplate(ctx context.Context, id string) (map[string]any, error) {
	return c.Post(ctx, "/templates/"+id+"/duplicate", map[string]any{})
}

// Webhooks

func (c *Client) Webhooks(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/webhooks", nil)
}

func (c *Client) Webhook(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/webhooks/"+id, nil)
}

// CreateWebhook registers an endpoint; nil events means email.sent, email.delivered and
// email.bounced.
func (c *Client) CreateWebhook(ctx context.Context, endpoint string, events []string) (map[string]any, error) {
	if events == nil {
		events = []string{"email.sent", "email.delivered", "email.bounced"}
	}
	return c.Post(ctx, "/webhooks", map[string]any{"url": endpoint, "events": events})
}

func (c *Client) DeleteWebhook(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/webhooks/"+id)
}
