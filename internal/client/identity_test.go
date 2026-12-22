package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestUserCredentialAndJwkRequests(t *testing.T) {
	var lastPath string
	var lastBody map[string]any
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		lastPath = r.URL.EscapedPath()
		if r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			lastBody = nil
			_ = json.Unmarshal(body, &lastBody)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/credentials"):
			_, _ = w.Write([]byte(`{"credential":{"krn":"u/credentials/password/1","user_krn":"u","type":"CREDENTIAL_TYPE_PASSWORD","title":"pw"}}`))
		case r.URL.Path == "/v1/users":
			_, _ = w.Write([]byte(`{"user":{"krn":"u","realm_krn":"r","username":"alice"}}`))
		case r.URL.Path == "/v1/jwks":
			_, _ = w.Write([]byte(`{"key":{"kid":"k1","algorithm":"RS256","use":"sig","public_key":"PUB"}}`))
		case strings.HasPrefix(r.URL.Path, "/v1/jwks/"):
			_, _ = w.Write([]byte(`{"key":{"kid":"k1","algorithm":"RS256","use":"sig","public_key":"PUB"}}`))
		default:
			http.NotFound(w, r)
		}
	})
	c := newTestClient(t, handler)
	ctx := context.Background()

	user, err := c.CreateUser(ctx, User{RealmKRN: "r", Username: "alice", Title: "Alice"})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if user.KRN != "u" {
		t.Fatalf("user KRN = %q", user.KRN)
	}
	userBody, ok := lastBody["user"].(map[string]any)
	if !ok || userBody["username"] != "alice" {
		t.Fatalf("unexpected user body: %#v", lastBody)
	}

	userKRN := "krn:kk:citadel:us-east-1:0:/realms/main/users/alice"
	cred, err := c.SetCredential(ctx, userKRN, Credential{Type: "CREDENTIAL_TYPE_PASSWORD", Value: "s3cret", Title: "pw"})
	if err != nil {
		t.Fatalf("SetCredential: %v", err)
	}
	if cred.Type != "CREDENTIAL_TYPE_PASSWORD" {
		t.Fatalf("credential = %#v", cred)
	}
	if !strings.Contains(lastPath, "%2F") {
		t.Fatalf("user KRN path was not escaped: %q", lastPath)
	}
	if lastBody["user_krn"] != userKRN || lastBody["type"] != "CREDENTIAL_TYPE_PASSWORD" {
		t.Fatalf("unexpected credential body: %#v", lastBody)
	}

	if _, err := c.CreateJwkKey(ctx, JwkKey{KID: "k1", Algorithm: "RS256", Use: "sig"}); err != nil {
		t.Fatalf("CreateJwkKey: %v", err)
	}
	if lastBody["algorithm"] != "RS256" || lastBody["use"] != "sig" {
		t.Fatalf("unexpected jwk body: %#v", lastBody)
	}
	if _, err := c.GetJwkKey(ctx, "k1"); err != nil {
		t.Fatalf("GetJwkKey: %v", err)
	}
}

func TestListRealmUserGroupMembersPages(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		if r.URL.Query().Get("page_token") == "" {
			_, _ = w.Write([]byte(`{"meta":{"next_page_token":"p2"},"members":[{"user_krn":"u1","membership_type":"member"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"meta":{},"members":[{"user_krn":"u2","membership_type":"admin"}]}`))
	})
	c := newTestClient(t, handler)
	members, err := c.ListRealmUserGroupMembers(context.Background(), "g")
	if err != nil {
		t.Fatalf("ListRealmUserGroupMembers: %v", err)
	}
	if len(members) != 2 || members[0].UserKRN != "u1" || members[1].UserKRN != "u2" {
		t.Fatalf("members = %#v", members)
	}
}
