# A secure vault in a group, protected against deletion.
resource "previder_secure_vault" "secrets" {
  name                  = "team-secrets"
  group                 = "dev-team"
  termination_protected = true
}

# The API returns the bootstrap token only during creation. Terraform keeps it
# in state, so restrict access to state and state backups.
output "secure_vault_token" {
  value     = previder_secure_vault.secrets.token
  sensitive = true
}
