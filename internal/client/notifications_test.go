package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestIdentityProviderAndNotificationRequests(t *testing.T) {
	var lastPath string
	var lastBody map[string]any
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		lastPath = r.URL.EscapedPath()
		if r.URL.RawQuery != "" {
			lastPath += "?" + r.URL.RawQuery
		}
		if r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			lastBody = nil
			_ = json.Unmarshal(body, &lastBody)
		}
		switch {
		case r.URL.Path == "/v1/identity-providers":
			_, _ = w.Write([]byte(`{"identity_provider":{"krn":"krn:ip","realm_krn":"r","name":"google","protocol":"IDENTITY_PROVIDER_PROTOCOL_OIDC","enabled":true,"client_id":"cid"}}`))
		case strings.Contains(r.URL.Path, "/email-accounts"):
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"accounts":[{"name":"primary","host":"smtp.example","port":587,"from_email":"a@b.c","tls_mode":"tls","enabled":true}]}`))
			} else {
				_, _ = w.Write([]byte(`{"account":{"name":"primary","host":"smtp.example","port":587,"from_email":"a@b.c","tls_mode":"tls","enabled":true}}`))
			}
		case strings.Contains(r.URL.Path, "/templates"):
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"template":{"name":"welcome","channel":"email","language":"en","version":2,"active":true,"subject":"Hi","body_text":"Body"}}`))
			} else {
				_, _ = w.Write([]byte(`{"template":{"name":"welcome","channel":"email","language":"en","version":2,"active":true}}`))
			}
		case strings.HasSuffix(r.URL.Path, "/webhook"):
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"config":{"url":"https://hook.example","method":"POST","enabled":true}}`))
			} else {
				_, _ = w.Write([]byte(`{}`))
			}
		case strings.HasSuffix(r.URL.Path, "/settings"):
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"settings":[{"key":"email.notification.channel","value":"email"}]}`))
			} else {
				_, _ = w.Write([]byte(`{}`))
			}
		default:
			http.NotFound(w, r)
		}
	})
	c := newTestClient(t, handler)
	ctx := context.Background()

	secret := "s3cret"
	if _, err := c.CreateIdentityProvider(ctx, IdentityProvider{
		RealmKRN: "r", Name: "google", Protocol: "IDENTITY_PROVIDER_PROTOCOL_OIDC",
		Issuer: "https://accounts.google.com", ClientID: "cid",
	}, &secret); err != nil {
		t.Fatalf("CreateIdentityProvider: %v", err)
	}
	if lastBody["client_secret"] != "s3cret" {
		t.Fatalf("missing top-level client_secret: %#v", lastBody)
	}
	providerBody, ok := lastBody["identity_provider"].(map[string]any)
	if !ok || providerBody["name"] != "google" {
		t.Fatalf("unexpected provider body: %#v", lastBody)
	}

	realmKRN := "krn:kk:citadel:us-east-1:0:/realms/main"
	if _, err := c.CreateEmailAccount(ctx, EmailAccountWrite{
		RealmKRN: realmKRN, Name: "primary", Host: ptrTest("smtp.example"), Port: ptrTestInt(587),
		FromEmail: ptrTest("a@b.c"), Password: &secret,
	}); err != nil {
		t.Fatalf("CreateEmailAccount: %v", err)
	}
	if !strings.Contains(lastPath, "%2F") {
		t.Fatalf("realm KRN path was not escaped: %q", lastPath)
	}
	if _, err := c.ListEmailAccounts(ctx, realmKRN); err != nil {
		t.Fatalf("ListEmailAccounts: %v", err)
	}

	if _, err := c.UploadTemplateForRealm(ctx, realmKRN, TemplateDefinition{
		Name: "welcome", Channel: "email", Language: "en", Subject: "Hi", BodyText: "Body",
	}, false); err != nil {
		t.Fatalf("UploadTemplateForRealm: %v", err)
	}
	if lastBody["realm_krn"] != realmKRN || lastBody["name"] != "welcome" {
		t.Fatalf("unexpected template body: %#v", lastBody)
	}
	if _, err := c.GetTemplate(ctx, realmKRN, "welcome", "email", "en"); err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	if !strings.Contains(lastPath, "channel=email") {
		t.Fatalf("template query missing channel: %q", lastPath)
	}

	if err := c.SetWebhookConfig(ctx, realmKRN, WebhookConfig{URL: "https://hook.example", Method: "POST", Enabled: true}); err != nil {
		t.Fatalf("SetWebhookConfig: %v", err)
	}
	if _, err := c.GetWebhookConfig(ctx, realmKRN); err != nil {
		t.Fatalf("GetWebhookConfig: %v", err)
	}
	if err := c.UpsertEntitySettings(ctx, realmKRN, map[string]string{"email.notification.channel": "email"}); err != nil {
		t.Fatalf("UpsertEntitySettings: %v", err)
	}
	if _, err := c.ListEntitySettings(ctx, realmKRN); err != nil {
		t.Fatalf("ListEntitySettings: %v", err)
	}
}

func ptrTest(s string) *string  { return &s }
func ptrTestInt(n int64) *int64 { return &n }
