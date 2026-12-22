provider "mintauth" {
  endpoint = var.mintauth_endpoint
  realm    = var.mintauth_realm
  username = var.mintauth_username
  # password is read from MINTAUTH_PASSWORD so it stays out of HCL.
}

module "realm" {
  source = "../../modules/mintauth-realm"

  realm = {
    name        = var.realm_name
    title       = var.realm_title
    description = "Realm managed by Terraform"
    partition   = "kk"
    region      = "us-east-1"
    parent_krn  = var.parent_realm_krn
  }

  scopes = {
    "${var.realm_name}:read" = {
      description = "Read ${var.realm_title} resources"
    }
  }

  clients = {
    "${var.realm_name}-app" = {
      name                       = "${var.realm_title} App"
      grant_types                = ["authorization_code", "refresh_token"]
      response_types             = ["code"]
      redirect_uris              = ["https://app.${var.realm_name}.example/callback"]
      token_endpoint_auth_method = "client_secret_basic"
      pkce_required              = true
      assigned_scopes            = ["${var.realm_name}:read"]
    }
  }
}
