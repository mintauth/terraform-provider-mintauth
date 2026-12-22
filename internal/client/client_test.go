package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	c, err := New(Config{
		Endpoint:   srv.URL,
		Realm:      "main",
		Username:   "admin",
		Password:   "password",
		ClientID:   "citadel-admin",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestTokenCachedAndRequestsCarryBearer(t *testing.T) {
	var mu sync.Mutex
	tokenCalls := 0
	getCalls := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/realms/main/protocol/openid-connect/token":
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse token form: %v", err)
			}
			if r.Form.Get("grant_type") != "password" || r.Form.Get("username") != "admin" ||
				r.Form.Get("password") != "password" || r.Form.Get("client_id") != "citadel-admin" {
				t.Errorf("unexpected token form: %v", r.Form)
			}
			mu.Lock()
			tokenCalls++
			mu.Unlock()
			_, _ = w.Write([]byte(`{"access_token":"tok-1","token_type":"Bearer","expires_in":3600}`))
		case strings.HasPrefix(r.URL.Path, "/v1/realms/"):
			if r.Header.Get("Authorization") != "Bearer tok-1" {
				t.Errorf("unexpected authorization: %q", r.Header.Get("Authorization"))
			}
			if !strings.Contains(r.URL.EscapedPath(), "%2F") {
				t.Errorf("KRN path was not escaped: %q", r.URL.EscapedPath())
			}
			mu.Lock()
			getCalls++
			mu.Unlock()
			_, _ = w.Write([]byte(`{"realm":{"krn":"krn:kk:citadel:us-east-1:0:/realms/acme","name":"acme","title":"Acme","partition":"kk","region":"us-east-1","parent_krn":"krn:kk:citadel:us-east-1:0:/realms/main"}}`))
		default:
			http.NotFound(w, r)
		}
	})
	c := newTestClient(t, handler)
	krn := "krn:kk:citadel:us-east-1:0:/realms/acme"

	for i := 0; i < 2; i++ {
		if _, err := c.GetRealm(context.Background(), krn); err != nil {
			t.Fatalf("GetRealm: %v", err)
		}
	}
	if tokenCalls != 1 {
		t.Fatalf("token calls = %d, want 1", tokenCalls)
	}
	if getCalls != 2 {
		t.Fatalf("get calls = %d, want 2", getCalls)
	}
}

func TestCreateRealmRequestShape(t *testing.T) {
	var got map[string]any
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/v1/realms" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		_, _ = w.Write([]byte(`{"realm":{"krn":"krn:kk:citadel:us-east-1:0:/realms/acme","name":"acme","title":"Acme","partition":"kk","region":"us-east-1","parent_krn":"krn:kk:citadel:us-east-1:0:/realms/main","labels":["a"],"metadata":{"k":"v"}}}`))
	})
	c := newTestClient(t, handler)
	realm, err := c.CreateRealm(context.Background(), Realm{
		Name: "acme", Title: "Acme", Partition: "kk", Region: "us-east-1",
		ParentKRN: "krn:kk:citadel:us-east-1:0:/realms/main",
		Labels:    []string{"a"}, Metadata: map[string]string{"k": "v"},
	})
	if err != nil {
		t.Fatalf("CreateRealm: %v", err)
	}
	if realm.KRN == "" {
		t.Fatal("missing created realm KRN")
	}
	realmBody, ok := got["realm"].(map[string]any)
	if !ok {
		t.Fatalf("request body missing realm wrapper: %#v", got)
	}
	if realmBody["name"] != "acme" || realmBody["parent_krn"] != "krn:kk:citadel:us-east-1:0:/realms/main" {
		t.Fatalf("unexpected realm body: %#v", realmBody)
	}
}

func TestSetClientScopesBody(t *testing.T) {
	var got map[string]any
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		if r.Method != http.MethodPut || !strings.HasSuffix(r.URL.Path, "/scopes") {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		_, _ = w.Write([]byte(`{"client":{"krn":"krn:kk:citadel:us-east-1:0:/realms/acme/clients/app","realm_krn":"krn:kk:citadel:us-east-1:0:/realms/acme","client_id":"app","name":"app","assigned_scopes":["read"]}}`))
	})
	c := newTestClient(t, handler)
	krn := "krn:kk:citadel:us-east-1:0:/realms/acme/clients/app"
	if _, err := c.SetClientScopes(context.Background(), krn, []string{"krn:kk:citadel:us-east-1:0:/realms/acme/scopes/read"}); err != nil {
		t.Fatalf("SetClientScopes: %v", err)
	}
	if got["client_krn"] != krn {
		t.Fatalf("client_krn = %#v, want %q", got["client_krn"], krn)
	}
	scopes, ok := got["scope_krns"].([]any)
	if !ok || len(scopes) != 1 {
		t.Fatalf("scope_krns = %#v", got["scope_krns"])
	}
}

func TestErrorMappingAndUnauthorizedRetry(t *testing.T) {
	tokenCalls := 0
	getCalls := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			tokenCalls++
			_, _ = w.Write([]byte(`{"access_token":"tok-` + string(rune('0'+tokenCalls)) + `","expires_in":3600}`))
			return
		}
		getCalls++
		if getCalls == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":16,"message":"unauthenticated"}`))
			return
		}
		if strings.Contains(r.URL.Path, "/missing") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":5,"message":"realm not found"}`))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":7,"message":"not authorized"}`))
	})
	c := newTestClient(t, handler)
	err := c.DeleteRealm(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/acme")
	if err == nil {
		t.Fatal("expected permission error")
	}
	if tokenCalls != 2 {
		t.Fatalf("token calls = %d, want 2 after 401 retry", tokenCalls)
	}
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.StatusCode != http.StatusForbidden || apiErr.Message != "not authorized" {
		t.Fatalf("unexpected error: %#v", err)
	}
	if !IsNotFound(&APIError{StatusCode: http.StatusNotFound}) {
		t.Fatal("IsNotFound did not recognize 404")
	}
	if IsNotFound(err) {
		t.Fatal("IsNotFound matched a 403")
	}
}

func TestNewRejectsPlainHTTPRemote(t *testing.T) {
	if _, err := New(Config{
		Endpoint: "http://api.example.com", Realm: "main",
		Username: "admin", Password: "password", ClientID: "citadel-admin",
	}); err == nil {
		t.Fatal("expected plain HTTP remote endpoint to be rejected")
	}
}

func TestTokenErrorIncludesOAuthDescription(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"invalid username or password"}`))
	})
	c := newTestClient(t, handler)
	err := c.DeleteRealm(context.Background(), "krn:kk:citadel:us-east-1:0:/realms/acme")
	if err == nil || !strings.Contains(err.Error(), "invalid username or password") {
		t.Fatalf("unexpected token error: %v", err)
	}
}
