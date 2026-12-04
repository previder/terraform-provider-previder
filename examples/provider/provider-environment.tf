# Configure the provider without secrets in code. The token is read from the
# PREVIDER_TOKEN environment variable and the API URL from PREVIDER_URL
# (default: https://portal.previder.nl/api/).
#
#   export PREVIDER_TOKEN="<MY PREVIDER TOKEN>"
#   terraform plan
provider "previder" {
  # Optionally act on behalf of a sub customer by default.
  customer = "<sub customer object id>"
}
