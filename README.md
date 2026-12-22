# Mintauth Terraform provider

Terraform provider for Mintauth/Citadel's `/v1` management API. It authenticates
with an administrator username and password using the OAuth 2.0 password grant
through the realm's provisioned public `citadel-admin` client, then uses the
resulting user access token for management requests.

## Provider configuration

Configure the connection at the root of the Terraform configuration. Keep the
password out of HCL, tfvars, and state by using the environment variable:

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
  # password from MINTAUTH_PASSWORD
}
```

Environment variables:

| Variable | Purpose |
| --- | --- |
| `MINTAUTH_ENDPOINT` | Citadel base URL, e.g. `https://api.mintauth.io` |
| `MINTAUTH_REALM` | Realm used for username/password authentication (e.g. `main`) |
| `MINTAUTH_USERNAME` | Administrator username |
| `MINTAUTH_PASSWORD` | Administrator password |
| `MINTAUTH_CLIENT_ID` | Optional OAuth client ID for the password grant; defaults to the provisioned public `citadel-admin` client |
| `MINTAUTH_CA_PEM` | Optional PEM CA bundle for the endpoint |

The endpoint must use HTTPS, except for loopback development endpoints.

Use a dedicated administrator account with the minimum realm permissions needed
for the resources you manage. Permissions are enforced by Citadel's OpenFGA
grants on the user, just as they are in the admin console. The provider does not
return secrets from Citadel; write-only inputs (credential values, email
account passwords, identity provider client secrets) are sensitive attributes
and are retained in Terraform state when configured. `mintauth_client` exposes
only `client_secret_set` as a read-only boolean.

## Repository layout

- Root Go module — Terraform provider source (`main.go`, `internal/`).
- `modules/mintauth-realm` — reusable realm, scope, client, email account, and template module.
- `examples/manage-realm` — runnable realm management example.
- `docs/terraform.md` — provider documentation.

## Resources

- `mintauth_realm`, `mintauth_scope`, `mintauth_client`
- `mintauth_user`, `mintauth_credential`
- `mintauth_signing_key`
- `mintauth_group`, `mintauth_group_member`
- `mintauth_tenant`, `mintauth_tenant_member`
- `mintauth_tenant_group`, `mintauth_tenant_group_member`
- `mintauth_permission`
- `mintauth_identity_provider`
- `mintauth_email_account`, `mintauth_notification_template`
- `mintauth_notification_webhook`, `mintauth_notification_delivery`

All resources support `terraform import <address> <krn>` using their canonical
Citadel KRN.

## Data sources

Read-only lookups are available for existing Citadel entities:

- `mintauth_realm` — by `krn` or unique `name`
- `mintauth_user` — by `krn` or `realm_krn` + `username`
- `mintauth_client` — by `krn` or `realm_krn` + `client_id`
- `mintauth_scope` — by `krn` or `realm_krn` + `name`
- `mintauth_credential` — by `krn`
- `mintauth_signing_key` — by `kid`
- `mintauth_group` — by `krn` or `realm_krn` + `path`
- `mintauth_tenant` — by `krn` or `realm_krn` + `name`
- `mintauth_tenant_group` — by `krn` or `tenant_krn` + `path`
- `mintauth_identity_provider` — by `krn` or `realm_krn` + `name`
- `mintauth_email_account` — by `realm_krn` + `name`
- `mintauth_notification_template` — by `realm_krn` + `name` (+ optional `channel`/`language`)
- `mintauth_notification_webhook` — by `realm_krn`
- `mintauth_notification_delivery` — by `realm_krn`

Example:

```hcl
data "mintauth_realm" "main" {
  name = "main"
}

data "mintauth_user" "admin" {
  realm_krn = data.mintauth_realm.main.krn
  username  = "admin"
}
```

## Development

The provider is the root Go module of this repository:

```bash
go test ./...
go vet ./...
go build -o bin/terraform-provider-mintauth .
terraform fmt -check -recursive modules examples
```

Use a Terraform CLI configuration with a `dev_overrides` entry for local
development against a disposable Citadel installation.

## Release

Pushing a tag such as `v0.1.0` runs `.github/workflows/release.yaml`, which
tests the provider and uses GoReleaser to publish a GitHub Release containing
platform zips (`linux`, `darwin`, `windows`), `SHA256SUMS`, and (when GPG
secrets are configured) `SHA256SUMS.sig`.

The workflow can also be dispatched manually with a tag such as `v0.1.0`: if
the tag does not exist, the workflow creates and pushes an annotated tag at the
selected ref before building; if it already exists, the workflow releases that
existing tag. This lets the release flow create the tag without a separate
local `git tag` / `git push` step.

Optional signing secrets for Terraform Registry publishing:

- `GPG_PRIVATE_KEY`
- `GPG_PASSPHRASE`

Without `GPG_PRIVATE_KEY`, releases are published unsigned.
