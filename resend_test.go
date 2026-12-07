package resend_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-resend"
)

func client() *resend.Client {
	cfg := resend.DefaultConfig()
	cfg.APIKey = "re_key"
	return resend.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{resend.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"id": "x1"}))
	ctx := app.Context()
	r := client()

	email, err := r.SendEmail(ctx, map[string]any{"from": "a@acme.com", "to": []string{"b@acme.com"}, "subject": "Hi", "html": "<p>Hi</p>"})
	if err != nil || email["id"] != "x1" {
		t.Fatalf("email = %v, %v", email, err)
	}
	if _, err := r.CreateContact(ctx, "aud_1", "ann@acme.com", resend.Contact{FirstName: "Ann"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Emails(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateBroadcast(ctx, "seg_1", "a@acme.com", "News", map[string]any{"html": "<p>x</p>", "subject": "ignored"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateWebhook(ctx, "https://acme.com/hook", nil); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.resend.com/emails" || !sent[0].HasHeader("Authorization", "Bearer re_key") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	contact, _ := sent[1].JSON[map[string]any]()
	if sent[1].URL != "https://api.resend.com/audiences/aud_1/contacts" ||
		!reflect.DeepEqual(contact, map[string]any{"first_name": "Ann", "email": "ann@acme.com"}) {
		t.Errorf("sent[1] = %s %v", sent[1].URL, contact)
	}
	if sent[2].URL != "https://api.resend.com/emails?limit=10" {
		t.Errorf("sent[2] = %s", sent[2].URL)
	}
	broadcast, _ := sent[3].JSON[map[string]any]()
	if !reflect.DeepEqual(broadcast, map[string]any{"html": "<p>x</p>", "subject": "News", "segment_id": "seg_1", "from": "a@acme.com"}) {
		t.Errorf("broadcast = %v", broadcast)
	}
	webhook, _ := sent[4].JSON[map[string]any]()
	if !reflect.DeepEqual(webhook["events"], []any{"email.sent", "email.delivered", "email.bounced"}) {
		t.Errorf("webhook = %v", webhook)
	}
}

func TestReportsErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{
		"statusCode": 422, "name": "validation_error", "message": "Invalid `to` field."}).WithStatus(422))

	_, err := client().SendEmail(app.Context(), map[string]any{})
	var api *resend.APIError
	if !errors.As(err, &api) || api.Status != 422 || api.Message != "Invalid `to` field." {
		t.Errorf("err = %v", err)
	}
}
