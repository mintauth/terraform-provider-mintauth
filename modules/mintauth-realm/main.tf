resource "mintauth_realm" "this" {
  name        = var.realm.name
  title       = var.realm.title
  description = var.realm.description
  labels      = var.realm.labels
  metadata    = var.realm.metadata
  partition   = var.realm.partition
  region      = var.realm.region
  parent_krn  = var.realm.parent_krn
}

resource "mintauth_scope" "this" {
  for_each = var.scopes

  realm_krn   = mintauth_realm.this.krn
  name        = each.key
  description = each.value.description
}

resource "mintauth_client" "this" {
  for_each = var.clients

  realm_krn                           = mintauth_realm.this.krn
  client_id                           = each.key
  name                                = each.value.name
  title                               = each.value.title
  description                         = each.value.description
  labels                              = each.value.labels
  metadata                            = each.value.metadata
  redirect_uris                       = each.value.redirect_uris
  grant_types                         = each.value.grant_types
  response_types                      = each.value.response_types
  token_endpoint_auth_method          = each.value.token_endpoint_auth_method
  pkce_required                       = each.value.pkce_required
  restrict_login                      = each.value.restrict_login
  allowed_scopes                      = each.value.allowed_scopes
  consent_required                    = each.value.consent_required
  post_logout_redirect_uris           = each.value.post_logout_redirect_uris
  allowed_ip_ranges                   = each.value.allowed_ip_ranges
  allowed_cert_thumbprints            = each.value.allowed_cert_thumbprints
  cert_auth_ca_pem                    = each.value.cert_auth_ca_pem
  cert_auth_subject_dn                = each.value.cert_auth_subject_dn
  access_token_ttl_seconds            = each.value.access_token_ttl_seconds
  refresh_token_ttl_seconds           = each.value.refresh_token_ttl_seconds
  id_token_ttl_seconds                = each.value.id_token_ttl_seconds
  client_assertion_jwks               = each.value.client_assertion_jwks
  allowed_resources                   = each.value.allowed_resources
  backchannel_logout_uri              = each.value.backchannel_logout_uri
  backchannel_logout_session_required = each.value.backchannel_logout_session_required
  assigned_scopes                     = each.value.assigned_scopes
}

resource "mintauth_email_account" "this" {
  for_each = var.email_accounts

  realm_krn        = mintauth_realm.this.krn
  name             = each.key
  host             = each.value.host
  port             = each.value.port
  username         = each.value.username
  password         = each.value.password
  from_email       = each.value.from_email
  from_name        = each.value.from_name
  tls_mode         = each.value.tls_mode
  skip_cert_verify = each.value.skip_cert_verify
  enabled          = each.value.enabled
}

resource "mintauth_notification_template" "this" {
  for_each = var.notification_templates

  realm_krn    = mintauth_realm.this.krn
  name         = each.value.name
  channel      = each.value.channel
  language     = each.value.language
  description  = each.value.description
  tags         = each.value.tags
  active       = each.value.active
  subject      = each.value.subject
  body_html    = each.value.body_html
  body_text    = each.value.body_text
  schema       = each.value.schema
  preview_data = each.value.preview_data
}
