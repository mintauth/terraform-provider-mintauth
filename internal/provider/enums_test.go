package provider

import (
	"reflect"
	"testing"
)

func TestEnumRoundTrips(t *testing.T) {
	grants := []string{
		"authorization_code",
		"client_credentials",
		"password",
		"refresh_token",
		"urn:ietf:params:oauth:grant-type:device_code",
		"urn:ietf:params:oauth:grant-type:token-exchange",
	}
	apiGrants, err := grantsToAPI(grants)
	if err != nil {
		t.Fatalf("grantsToAPI: %v", err)
	}
	if got := grantsFromAPI(apiGrants); !reflect.DeepEqual(got, grants) {
		t.Fatalf("grants round-trip = %#v, want %#v", got, grants)
	}
	if _, err := grantsToAPI([]string{"bogus"}); err == nil {
		t.Fatal("expected unsupported grant to fail")
	}

	responses := []string{"code"}
	apiResponses, err := responseTypesToAPI(responses)
	if err != nil {
		t.Fatalf("responseTypesToAPI: %v", err)
	}
	if got := responseTypesFromAPI(apiResponses); !reflect.DeepEqual(got, responses) {
		t.Fatalf("response types round-trip = %#v, want %#v", got, responses)
	}

	authMethods := []string{
		"none",
		"client_secret_basic",
		"client_secret_post",
		"tls_client_auth",
		"self_signed_tls_client_auth",
		"private_key_jwt",
	}
	for _, method := range authMethods {
		apiMethod, err := authMethodToAPI(method)
		if err != nil {
			t.Fatalf("authMethodToAPI(%q): %v", method, err)
		}
		if got := authMethodFromAPI(apiMethod); got != method {
			t.Fatalf("auth method round-trip for %q = %q", method, got)
		}
	}
	if _, err := authMethodToAPI("bogus"); err == nil {
		t.Fatal("expected unsupported auth method to fail")
	}

	for _, method := range []string{"password", "totp", "device", "fingerprint", "passkey", "recovery_code"} {
		apiType, err := credentialTypeToAPI(method)
		if err != nil {
			t.Fatalf("credentialTypeToAPI(%q): %v", method, err)
		}
		if got := credentialTypeFromAPI(apiType); got != method {
			t.Fatalf("credential type round-trip for %q = %q", method, got)
		}
	}
	if _, err := credentialTypeToAPI("bogus"); err == nil {
		t.Fatal("expected unsupported credential type to fail")
	}
}
