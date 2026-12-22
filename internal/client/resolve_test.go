package client

import (
	"context"
	"net/http"
	"testing"
)

func TestResolveRealm(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		if r.URL.Path != "/v1/realms:resolve" || r.URL.Query().Get("name") != "acme" {
			t.Errorf("unexpected request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"realm":{"krn":"krn:kk:citadel:us-east-1:0:/realms/acme","name":"acme","title":"Acme","partition":"kk","region":"us-east-1","parent_krn":"krn:kk:citadel:us-east-1:0:/realms/main"}}`))
	})
	c := newTestClient(t, handler)
	realm, err := c.ResolveRealm(context.Background(), "acme")
	if err != nil {
		t.Fatalf("ResolveRealm: %v", err)
	}
	if realm.KRN == "" || realm.Name != "acme" {
		t.Fatalf("realm = %#v", realm)
	}
}
