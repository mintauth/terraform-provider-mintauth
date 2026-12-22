variable "realm" {
  description = "Realm to create under parent_krn."
  type = object({
    name        = string
    title       = string
    description = optional(string)
    labels      = optional(list(string))
    metadata    = optional(map(string))
    partition   = string
    region      = string
    parent_krn  = string
  })
}

variable "scopes" {
  description = "Realm OAuth scope catalog, keyed by scope name."
  type = map(object({
    description = optional(string)
  }))
  default = {}
}

variable "clients" {
  description = "OIDC clients to create in the realm, keyed by client_id."
  type = map(object({
    name                                = optional(string)
    title                               = optional(string)
    description                         = optional(string)
    labels                              = optional(list(string))
    metadata                            = optional(map(string))
    redirect_uris                       = optional(list(string))
    grant_types                         = optional(list(string))
    response_types                      = optional(list(string))
    token_endpoint_auth_method          = optional(string)
    pkce_required                       = optional(bool)
    restrict_login                      = optional(bool)
    allowed_scopes                      = optional(list(string))
    consent_required                    = optional(bool)
    post_logout_redirect_uris           = optional(list(string))
    allowed_ip_ranges                   = optional(list(string))
    allowed_cert_thumbprints            = optional(list(string))
    cert_auth_ca_pem                    = optional(string)
    cert_auth_subject_dn                = optional(string)
    access_token_ttl_seconds            = optional(number)
    refresh_token_ttl_seconds           = optional(number)
    id_token_ttl_seconds                = optional(number)
    client_assertion_jwks               = optional(string)
    allowed_resources                   = optional(list(string))
    backchannel_logout_uri              = optional(string)
    backchannel_logout_session_required = optional(bool)
    assigned_scopes                     = optional(list(string))
  }))
  default = {}
}
