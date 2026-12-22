output "realm_krn" {
  description = "Canonical KRN of the created realm."
  value       = mintauth_realm.this.krn
}

output "scope_krns" {
  description = "Map of scope name to canonical scope KRN."
  value       = { for name, scope in mintauth_scope.this : name => scope.krn }
}

output "client_krns" {
  description = "Map of client_id to canonical client KRN."
  value       = { for clientID, client in mintauth_client.this : clientID => client.krn }
}

output "client_ids" {
  description = "Map of client_id to client_id (input keys), useful for indexing."
  value       = { for clientID, client in mintauth_client.this : clientID => client.client_id }
}
