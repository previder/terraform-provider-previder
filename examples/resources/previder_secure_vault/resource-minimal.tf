# A secure vault with only the required arguments.
resource "previder_secure_vault" "minimal" {
  name = "app-secrets"
}
