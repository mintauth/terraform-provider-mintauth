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

variable "email_accounts" {
  description = "Realm outbound SMTP email accounts, keyed by account name."
  type = map(object({
    host             = string
    port             = number
    username         = optional(string)
    password         = string
    from_email       = string
    from_name        = optional(string)
    tls_mode         = optional(string)
    skip_cert_verify = optional(bool)
    enabled          = optional(bool)
  }))
  default = {}
}

variable "notification_templates" {
  description = "Realm notification templates, keyed by a unique template key (for example \"welcome/email/en\")."
  type = map(object({
    name         = string
    channel      = optional(string)
    language     = string
    description  = optional(string)
    tags         = optional(list(string))
    active       = optional(bool)
    subject      = optional(string)
    body_html    = optional(string)
    body_text    = optional(string)
    schema       = optional(string)
    preview_data = optional(string)
  }))
  default = {}
}
