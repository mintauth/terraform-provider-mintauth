package client

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestTokenResponseAcceptsStringExpiresIn(t *testing.T) {
	tokenCalls := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			tokenCalls++
			_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":"3600"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("unexpected authorization: %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"realm":{"krn":"krn:kk:citadel:us-east-1:0:/realms/main","name":"main","title":"Mintauth","partition":"kk","region":"us-east-1"}}`))
	})
	c := newTestClient(t, handler)
	for i := 0; i < 2; i++ {
		if _, err := c.GetRealm(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/main"); err != nil {
			t.Fatalf("GetRealm: %v", err)
		}
	}
	if tokenCalls != 1 {
		t.Fatalf("token calls = %d, want 1", tokenCalls)
	}
}

func TestClientModelAcceptsStringTTLFields(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":"3600"}`))
			return
		}
		_, _ = w.Write([]byte(`{"client":{"krn":"krn:kk:citadel:us-east-1:0:/realms/main/clients/app","realm_krn":"krn:kk:citadel:us-east-1:0:/realms/main","client_id":"app","access_token_ttl_seconds":"300","refresh_token_ttl_seconds":"600","id_token_ttl_seconds":"120"}}`))
	})
	c := newTestClient(t, handler)
	client, err := c.GetClient(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/main/clients/app")
	if err != nil {
		t.Fatalf("GetClient: %v", err)
	}
	if client.AccessTokenTTLSeconds == nil || *client.AccessTokenTTLSeconds != 300 ||
		client.RefreshTokenTTLSeconds == nil || *client.RefreshTokenTTLSeconds != 600 ||
		client.IDTokenTTLSeconds == nil || *client.IDTokenTTLSeconds != 120 {
		t.Fatalf("unexpected TTL fields: access=%v refresh=%v id=%v", client.AccessTokenTTLSeconds, client.RefreshTokenTTLSeconds, client.IDTokenTTLSeconds)
	}
}

func TestNotificationModelsAcceptStringIntFields(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/realms/main/protocol/openid-connect/token":
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":"3600"}`))
		case strings.HasSuffix(r.URL.Path, "/email-accounts"):
			_, _ = w.Write([]byte(`{"accounts":[{"name":"primary","host":"smtp.example","port":"587","enabled":true}]}`))
		case strings.HasSuffix(r.URL.Path, "/templates") && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"template":{"name":"welcome","channel":"email","language":"en","version":"3","active":true}}`))
		case strings.HasSuffix(r.URL.Path, "/templates/welcome"):
			_, _ = w.Write([]byte(`{"template":{"name":"welcome","channel":"email","language":"en","version":"2","active":true}}`))
		default:
			http.NotFound(w, r)
		}
	})
	c := newTestClient(t, handler)
	accounts, err := c.ListEmailAccounts(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/main")
	if err != nil {
		t.Fatalf("ListEmailAccounts: %v", err)
	}
	if len(accounts) != 1 || accounts[0].Port != 587 {
		t.Fatalf("accounts = %#v", accounts)
	}
	template, err := c.GetTemplate(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/main", "welcome", "email", "en")
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	if template.Version != 2 {
		t.Fatalf("template version = %d, want 2", template.Version)
	}
	uploaded, err := c.UploadTemplateForRealm(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/main", TemplateDefinition{
		Name: "welcome", Channel: "email", Language: "en",
	}, true)
	if err != nil {
		t.Fatalf("UploadTemplateForRealm: %v", err)
	}
	if uploaded.Version != 3 {
		t.Fatalf("uploaded version = %d, want 3", uploaded.Version)
	}
}

func TestFlexInt64RejectsInvalidValue(t *testing.T) {
	var v flexInt64
	if err := v.UnmarshalJSON([]byte(`"not-a-number"`)); err == nil {
		t.Fatal("expected error for invalid int64 string")
	}
}
