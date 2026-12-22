# Manage a Mintauth realm with Terraform

This example creates a child realm with an OAuth scope and an OIDC client using
the Mintauth Terraform provider. The provider authenticates as an administrator
with the OAuth 2.0 password grant, so no management client needs to be created.

## 1. Prepare an administrator account

Use an administrator account in the auth realm (for example `main`) that has the
realm permissions needed to manage the target resources. The bootstrap `admin`
account has full operator grants on the main realm; for production use a
dedicated account with only the permissions you need:

- `add_child_realm`, `read`, `write`
- `add_client`, `remove_client`, `list_clients`
- any relation required by other attributes or resources you manage

The account must have a password credential set. Keep the password in your
secret manager or CI environment as `MINTAUTH_PASSWORD`; never commit it or put
it in tfvars.

## 2. Run Terraform

```bash
export MINTAUTH_PASSWORD="..." # from your secret manager

terraform init
terraform plan \
  -var="mintauth_endpoint=https://api.mintauth.io" \
  -var="mintauth_username=admin" \
  -var="parent_realm_krn=krn:kk:citadel:us-east-1:0:/realms/main"
terraform apply \
  -var="mintauth_endpoint=https://api.mintauth.io" \
  -var="mintauth_username=admin" \
  -var="parent_realm_krn=krn:kk:citadel:us-east-1:0:/realms/main"
```

The provider also reads `MINTAUTH_ENDPOINT`, `MINTAUTH_REALM`,
`MINTAUTH_USERNAME`, `MINTAUTH_PASSWORD`, optional `MINTAUTH_CLIENT_ID`
(defaults to the provisioned public `citadel-admin` client), and optional
`MINTAUTH_CA_PEM` from the environment.

## Destroy

`terraform destroy` deletes the client, scope, and realm. The created realm has
no implicit `delete` grant; grant the necessary permissions to the admin
account deliberately if Terraform should destroy the realm.

## Importing existing resources

Each resource supports KRN imports:

```bash
terraform import 'module.realm.mintauth_client.this["acme-app"]' \
  'krn:kk:citadel:us-east-1:0:/realms/acme/clients/acme-app'
```
