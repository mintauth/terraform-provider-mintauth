package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestTenantAndMemberRequests(t *testing.T) {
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
		case r.URL.Path == "/v1/tenants":
			_, _ = w.Write([]byte(`{"tenant":{"krn":"t","realm_krn":"r","name":"acme"}}`))
		case strings.HasSuffix(r.URL.Path, "/members") && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"members":[{"tenant_krn":"t","user_krn":"u","membership_type":"member"}]}`))
		case strings.HasSuffix(r.URL.Path, "/members"):
			if r.URL.Query().Get("page_token") == "" {
				_, _ = w.Write([]byte(`{"meta":{"next_page_token":"p2"},"members":[{"user_krn":"u1","membership_type":"member"}]}`))
			} else {
				_, _ = w.Write([]byte(`{"meta":{},"members":[{"user_krn":"u2","membership_type":"admin"}]}`))
			}
		case r.URL.Path == "/v1/tenant-user-groups":
			_, _ = w.Write([]byte(`{"group":{"krn":"tg","tenant_krn":"t","name":"ops","path":"ops"}}`))
		default:
			http.NotFound(w, r)
		}
	})
	c := newTestClient(t, handler)
	ctx := context.Background()

	if _, err := c.CreateTenant(ctx, Tenant{RealmKRN: "r", Name: "acme", Title: "Acme"}); err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	tenantBody, ok := lastBody["tenant"].(map[string]any)
	if !ok || tenantBody["name"] != "acme" {
		t.Fatalf("unexpected tenant body: %#v", lastBody)
	}

	tenantKRN := "krn:kk:citadel:us-east-1:0:/realms/main/tenants/acme"
	if _, err := c.AddTenantMembers(ctx, tenantKRN, []TenantMemberInput{{UserKRN: "u", MembershipType: "member"}}); err != nil {
		t.Fatalf("AddTenantMembers: %v", err)
	}
	if !strings.Contains(lastPath, "%2F") {
		t.Fatalf("tenant KRN path was not escaped: %q", lastPath)
	}
	if lastBody["tenant_krn"] != tenantKRN {
		t.Fatalf("unexpected tenant member body: %#v", lastBody)
	}
	members, err := c.ListTenantMembers(ctx, tenantKRN)
	if err != nil {
		t.Fatalf("ListTenantMembers: %v", err)
	}
	if len(members) != 2 || members[0].UserKRN != "u1" || members[1].UserKRN != "u2" {
		t.Fatalf("members = %#v", members)
	}

	if _, err := c.CreateTenantUserGroup(ctx, TenantUserGroup{TenantKRN: "t", Name: "ops"}); err != nil {
		t.Fatalf("CreateTenantUserGroup: %v", err)
	}
	groupBody, ok := lastBody["group"].(map[string]any)
	if !ok || groupBody["name"] != "ops" {
		t.Fatalf("unexpected tenant group body: %#v", lastBody)
	}
}
