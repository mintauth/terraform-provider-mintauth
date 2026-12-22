package provider

import (
	"fmt"
	"strings"
)

// The management API is protojson: enums are sent and returned as proto enum
// names (for example GRANT_TYPE_CLIENT_CREDENTIALS). Terraform configuration
// uses the OAuth names persisted by Citadel (for example client_credentials).

var grantTypesToAPI = map[string]string{
	"authorization_code": "GRANT_TYPE_AUTHORIZATION_CODE",
	"client_credentials": "GRANT_TYPE_CLIENT_CREDENTIALS",
	"password":           "GRANT_TYPE_PASSWORD",
	"refresh_token":      "GRANT_TYPE_REFRESH_TOKEN",
	"urn:ietf:params:oauth:grant-type:device_code":    "GRANT_TYPE_DEVICE_CODE",
	"urn:ietf:params:oauth:grant-type:token-exchange": "GRANT_TYPE_TOKEN_EXCHANGE",
}

var grantTypesFromAPI = map[string]string{
	"GRANT_TYPE_AUTHORIZATION_CODE": "authorization_code",
	"GRANT_TYPE_CLIENT_CREDENTIALS": "client_credentials",
	"GRANT_TYPE_PASSWORD":           "password",
	"GRANT_TYPE_REFRESH_TOKEN":      "refresh_token",
	"GRANT_TYPE_DEVICE_CODE":        "urn:ietf:params:oauth:grant-type:device_code",
	"GRANT_TYPE_TOKEN_EXCHANGE":     "urn:ietf:params:oauth:grant-type:token-exchange",
}

func grantsToAPI(names []string) ([]string, error) {
	if names == nil {
		return nil, nil
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		apiName, ok := grantTypesToAPI[name]
		if !ok {
			// Be liberal for users who already pass a proto enum name.
			if _, known := grantTypesFromAPI[name]; known {
				apiName = name
			} else {
				return nil, fmt.Errorf("unsupported grant_type %q", name)
			}
		}
		out = append(out, apiName)
	}
	return out, nil
}

func grantsFromAPI(values []string) []string {
	if values == nil {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if friendly, ok := grantTypesFromAPI[value]; ok {
			out = append(out, friendly)
		} else {
			out = append(out, value)
		}
	}
	return out
}

var responseTypesToAPIMap = map[string]string{
	"code": "RESPONSE_TYPE_CODE",
}

var responseTypesFromAPIMap = map[string]string{
	"RESPONSE_TYPE_CODE": "code",
}

func responseTypesToAPI(names []string) ([]string, error) {
	if names == nil {
		return nil, nil
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		apiName, ok := responseTypesToAPIMap[name]
		if !ok {
			if _, known := responseTypesFromAPIMap[name]; known {
				apiName = name
			} else {
				return nil, fmt.Errorf("unsupported response_type %q", name)
			}
		}
		out = append(out, apiName)
	}
	return out, nil
}

func responseTypesFromAPI(values []string) []string {
	if values == nil {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if friendly, ok := responseTypesFromAPIMap[value]; ok {
			out = append(out, friendly)
		} else {
			out = append(out, value)
		}
	}
	return out
}

var authMethodsToAPI = map[string]string{
	"none":                        "TOKEN_ENDPOINT_AUTH_METHOD_NONE",
	"client_secret_basic":         "TOKEN_ENDPOINT_AUTH_METHOD_CLIENT_SECRET_BASIC",
	"client_secret_post":          "TOKEN_ENDPOINT_AUTH_METHOD_CLIENT_SECRET_POST",
	"tls_client_auth":             "TOKEN_ENDPOINT_AUTH_METHOD_TLS_CLIENT_AUTH",
	"self_signed_tls_client_auth": "TOKEN_ENDPOINT_AUTH_METHOD_SELF_SIGNED_TLS_CLIENT_AUTH",
	"private_key_jwt":             "TOKEN_ENDPOINT_AUTH_METHOD_PRIVATE_KEY_JWT",
}

var authMethodsFromAPI = map[string]string{
	"TOKEN_ENDPOINT_AUTH_METHOD_NONE":                        "none",
	"TOKEN_ENDPOINT_AUTH_METHOD_CLIENT_SECRET_BASIC":         "client_secret_basic",
	"TOKEN_ENDPOINT_AUTH_METHOD_CLIENT_SECRET_POST":          "client_secret_post",
	"TOKEN_ENDPOINT_AUTH_METHOD_TLS_CLIENT_AUTH":             "tls_client_auth",
	"TOKEN_ENDPOINT_AUTH_METHOD_SELF_SIGNED_TLS_CLIENT_AUTH": "self_signed_tls_client_auth",
	"TOKEN_ENDPOINT_AUTH_METHOD_PRIVATE_KEY_JWT":             "private_key_jwt",
}

func authMethodToAPI(name string) (string, error) {
	if name == "" {
		return "", nil
	}
	if apiName, ok := authMethodsToAPI[name]; ok {
		return apiName, nil
	}
	if _, ok := authMethodsFromAPI[strings.TrimSpace(name)]; ok {
		return strings.TrimSpace(name), nil
	}
	return "", fmt.Errorf("unsupported token_endpoint_auth_method %q", name)
}

func authMethodFromAPI(value string) string {
	if value == "" {
		return ""
	}
	if friendly, ok := authMethodsFromAPI[value]; ok {
		return friendly
	}
	return value
}

var credentialTypesToAPI = map[string]string{
	"password":      "CREDENTIAL_TYPE_PASSWORD",
	"totp":          "CREDENTIAL_TYPE_TOTP",
	"passkey":       "CREDENTIAL_TYPE_PASSKEY",
	"recovery_code": "CREDENTIAL_TYPE_RECOVERY_CODE",
	"device":        "CREDENTIAL_TYPE_DEVICE",
	"fingerprint":   "CREDENTIAL_TYPE_FINGERPRINT",
}

var credentialTypesFromAPI = map[string]string{
	"CREDENTIAL_TYPE_PASSWORD":      "password",
	"CREDENTIAL_TYPE_TOTP":          "totp",
	"CREDENTIAL_TYPE_PASSKEY":       "passkey",
	"CREDENTIAL_TYPE_RECOVERY_CODE": "recovery_code",
	"CREDENTIAL_TYPE_DEVICE":        "device",
	"CREDENTIAL_TYPE_FINGERPRINT":   "fingerprint",
}

func credentialTypeToAPI(name string) (string, error) {
	if apiName, ok := credentialTypesToAPI[name]; ok {
		return apiName, nil
	}
	if _, ok := credentialTypesFromAPI[name]; ok {
		return name, nil
	}
	return "", fmt.Errorf("unsupported credential type %q", name)
}

func credentialTypeFromAPI(value string) string {
	if friendly, ok := credentialTypesFromAPI[value]; ok {
		return friendly
	}
	return value
}

var identityProviderProtocolsToAPI = map[string]string{
	"oidc": "IDENTITY_PROVIDER_PROTOCOL_OIDC",
	"saml": "IDENTITY_PROVIDER_PROTOCOL_SAML",
}

var identityProviderProtocolsFromAPI = map[string]string{
	"IDENTITY_PROVIDER_PROTOCOL_OIDC": "oidc",
	"IDENTITY_PROVIDER_PROTOCOL_SAML": "saml",
}

func identityProviderProtocolToAPI(value string) (string, error) {
	if apiValue, ok := identityProviderProtocolsToAPI[value]; ok {
		return apiValue, nil
	}
	if _, ok := identityProviderProtocolsFromAPI[value]; ok {
		return value, nil
	}
	return "", fmt.Errorf("unsupported identity provider protocol %q", value)
}

func identityProviderProtocolFromAPI(value string) string {
	if friendly, ok := identityProviderProtocolsFromAPI[value]; ok {
		return friendly
	}
	return value
}
