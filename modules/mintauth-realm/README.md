# mintauth-realm module

Creates a Citadel realm together with its OAuth scope catalog, OIDC clients,
notification email accounts, and notification templates. The provider must be
configured in the root module; this module consumes the inherited `mintauth`
provider.

## Usage

```hcl
provider "mintauth" {
  endpoint = "https://api.mintauth.io"
  realm    = "main"
  username = var.mintauth_username
  # MINTAUTH_PASSWORD from the environment or CI secret store
}

module "acme" {
  source = "../modules/mintauth-realm"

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
      schema    = jsonencode({
        type = "object"
        properties = {
          Code = { type = "string" }
        }
        required = ["Code"]
      })
    }
  }
}
```

Each `email_accounts` entry is keyed by account name. Each
`notification_templates` entry is keyed by a unique Terraform key; the
`name`, optional `channel` (defaults to `email`), and `language` identify the
Citadel template.

## Permissions

The authenticated administrator needs the appropriate realm permissions for the
resources managed by the module. For the example above, grant the user on the
parent realm:

- `add_child_realm`, `read`, `write`
- `add_client`, `remove_client`, `list_clients`

If the same user must manage the new child realm afterwards, also grant the
explicit child-realm relations or `full_access_to_child_realm` on the parent
realm (a deliberate full delegation; grant only when required). `delete` and
permission-management relations are never granted implicitly.

## Secrets

The module neither authenticates a client nor manages client secrets. The
provider uses the administrator username/password, and generated client secrets
should live in your secret manager. `mintauth_client` exposes only
`client_secret_set`. Email account passwords are write-only at Citadel but are
still retained in Terraform state; pass them from a secret manager or CI
variable and secure state accordingly.
