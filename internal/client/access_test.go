package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func TestAccessGrantRequests(t *testing.T) {
	var lastMethod, lastPath string
	var lastQuery string
	var lastBody map[string]any
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/realms/main/protocol/openid-connect/token" {
			_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":3600}`))
			return
		}
		lastMethod = r.Method
		lastPath = r.URL.Path
		lastQuery = r.URL.RawQuery
		lastBody = nil
		if r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &lastBody)
		}
		switch r.URL.Path {
		case "/v1/access/grants":
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`{"grants":[{"subject_krn":"s","relation":"read","object_krn":"o"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{}`))
		case "/v1/access/grants/revoke":
			_, _ = w.Write([]byte(`{}`))
		default:
			http.NotFound(w, r)
		}
	})
	c := newTestClient(t, handler)
	ctx := context.Background()
	object := "krn:kk:citadel:us-east-1:0:/realms/main"
	subject := object + "/users/alice"

	if err := c.GrantAccess(ctx, object, "write", []string{subject}); err != nil {
		t.Fatalf("GrantAccess: %v", err)
	}
	if lastMethod != http.MethodPost || lastPath != "/v1/access/grants" {
		t.Fatalf("unexpected grant request: %s %s", lastMethod, lastPath)
	}
	if lastBody["object_krn"] != object || lastBody["relation"] != "write" {
		t.Fatalf("unexpected grant body: %#v", lastBody)
	}
	subjects, ok := lastBody["subject_krns"].([]any)
	if !ok || len(subjects) != 1 || subjects[0] != subject {
		t.Fatalf("unexpected grant subjects: %#v", lastBody)
	}

	grants, err := c.ListAccessGrants(ctx, object)
	if err != nil {
		t.Fatalf("ListAccessGrants: %v", err)
	}
	if lastMethod != http.MethodGet || lastPath != "/v1/access/grants" || lastQuery != "object_krn="+url.QueryEscape(object) {
		t.Fatalf("unexpected list request: %s %s?%s", lastMethod, lastPath, lastQuery)
	}
	if len(grants) != 1 || grants[0].SubjectKRN != "s" || grants[0].Relation != "read" || grants[0].ObjectKRN != "o" {
		t.Fatalf("grants = %#v", grants)
	}

	if err := c.RevokeAccess(ctx, object, "write", []string{subject}); err != nil {
		t.Fatalf("RevokeAccess: %v", err)
	}
	if lastMethod != http.MethodPost || lastPath != "/v1/access/grants/revoke" {
		t.Fatalf("unexpected revoke request: %s %s", lastMethod, lastPath)
	}
	if lastBody["object_krn"] != object || lastBody["relation"] != "write" {
		t.Fatalf("unexpected revoke body: %#v", lastBody)
	}
	subjects, ok = lastBody["subject_krns"].([]any)
	if !ok || len(subjects) != 1 || subjects[0] != subject {
		t.Fatalf("unexpected revoke subjects: %#v", lastBody)
	}
}
