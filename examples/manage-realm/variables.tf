variable "mintauth_endpoint" {
  description = "Citadel base URL, e.g. https://api.mintauth.io."
  type        = string
}

variable "mintauth_realm" {
  description = "Realm used for username/password authentication."
  type        = string
  default     = "main"
}

variable "mintauth_username" {
  description = "Administrator username. The password is read from MINTAUTH_PASSWORD."
  type        = string
}

variable "parent_realm_krn" {
  description = "KRN of the parent realm where the new realm is created."
  type        = string
}

variable "realm_name" {
  description = "URL-safe slug for the new realm."
  type        = string
  default     = "acme"
}

variable "realm_title" {
  description = "Human-readable title for the new realm."
  type        = string
  default     = "Acme"
}
