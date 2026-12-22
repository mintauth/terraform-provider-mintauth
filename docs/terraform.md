---
title: Terraform
description: Manage realms, scopes, and OIDC clients declaratively with the Mintauth Terraform provider.
group: Build
order: 13
---

Mintauth has a Terraform provider for its `/v1` management API. Automation
authenticates with an administrator username and password using the OAuth 2.0
password grant, then uses the resulting user access token for management
requests. Authorisation is enforced by the administrator's OpenFGA grants.

## 1. Configure the provider

Use an administrator account in the auth realm (for example `main`) with the
realm permissions needed for the resources you manage. Keep the password in
your secret manager or CI environment as `MINTAUTH_PASSWORD`:

```hcl
terraform {
  required_providers {
    mintauth = {
      source  = "mintauth/mintauth"
      version = "~> 0.1"
    }
  }
}

provider "mintauth" {
  endpoint = "https://api.mintauth.io"
  realm    = "main"
  username = var.mintauth_username
  # password is read from MINTAUTH_PASSWORD
}
```

Provider inputs can also come from `MINTAUTH_ENDPOINT`, `MINTAUTH_REALM`,
`MINTAUTH_USERNAME`, `MINTAUTH_PASSWORD`, optional `MINTAUTH_CLIENT_ID`
(defaults to the provisioned public `citadel-admin` client), and optional
`MINTAUTH_CA_PEM`. The endpoint must use HTTPS (loopback is allowed for local
development).

## 2. Use the realm module

```hcl
module "acme" {
  source = "./terraform/modules/mintauth-realm"

  realm = {
    name       = "acme"
    title      = "Acme"
    partition  = "kk"
    region     = "us-east-1"
    parent_krn = "krn:kk:citadel:us-east-1:0:/realms/main"
  }

  scopes = {
    "acme:read" = { description = "Read Acme resources" }
  }

  clients = {
    "acme-app" = {
      name                       = "Acme App"
      grant_types                = ["authorization_code", "refresh_token"]
      response_types             = ["code"]
      redirect_uris              = ["https://app.acme.example/callback"]
      token_endpoint_auth_method = "client_secret_basic"
      pkce_required              = true
      assigned_scopes            = ["acme:read"]
    }
  }
}
```

The module can also create notification email accounts and templates:

```hcl
module "acme" {
  # ...existing realm, scopes, and clients...

  email_accounts = {
    "primary" = {
      host       = "smtp.example.com"
      port       = 587
      username   = "notifications@acme.example"
      password   = var.smtp_password
      from_email = "notifications@acme.example"
      from_name  = "Acme Notifications"
      tls_mode   = "tls"
      enabled    = true
    }
  }

  notification_templates = {
    "password-reset/email/en" = {
      name      = "password_reset"
      channel   = "email"
      language  = "en"
      subject   = "Reset your Acme password"
      body_text = "Use this code to reset your password: {{ .Code }}"
    }
  }
}
```

The module creates the realm, its scope catalog, clients, notification email
accounts, and notification templates. The provider is configured once at the
root; reusable modules inherit it.

## Resources

- **Directory:** `mintauth_realm`, `mintauth_user`, `mintauth_client`,
  `mintauth_credential`, `mintauth_scope`, `mintauth_signing_key`
- **Groups:** `mintauth_group`, `mintauth_group_member`
- **Tenancy:** `mintauth_tenant`, `mintauth_tenant_member`,
  `mintauth_tenant_group`, `mintauth_tenant_group_member`
- **Permissions:** `mintauth_permission`
- **Federation:** `mintauth_identity_provider`
- **Notifications:** `mintauth_email_account`,
  `mintauth_notification_template`, `mintauth_notification_webhook`,
  `mintauth_notification_delivery`

Most resources support `terraform import` by canonical KRN; membership and
account resources use the composite import IDs documented in the provider
README. Client secret values are never managed or returned; `mintauth_client`
exposes only `client_secret_set` as a computed boolean, while credential,
email-account, and identity-provider secrets are sensitive inputs retained in
Terraform state when configured.

## Data sources

Read-only lookups are available for existing entities:

- `mintauth_realm`, `mintauth_user`, `mintauth_client`, `mintauth_scope`,
  `mintauth_credential`, `mintauth_signing_key`, `mintauth_group`
- `mintauth_tenant`, `mintauth_tenant_group`, `mintauth_identity_provider`
- `mintauth_email_account`, `mintauth_notification_template`,
  `mintauth_notification_webhook`, `mintauth_notification_delivery`

For example:

```hcl
data "mintauth_realm" "main" {
  name = "main"
}

data "mintauth_client" "existing_app" {
  realm_krn = data.mintauth_realm.main.krn
  client_id = "existing-app"
}
```

Entities can usually be looked up by canonical KRN or by their natural key
(realm plus username/client_id/name/path, or tenant plus group path).

## Secrets and destruction

Keep the administrator password in an environment variable or CI secret store
rather than HCL/tfvars. The provider does not create client secrets. Destroying
a realm requires the admin account to hold `delete` on the realm (or
`remove_child_realm` on the parent); it is never granted implicitly.
