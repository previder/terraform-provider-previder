terraform {
  required_providers {
    previder = {
      source  = "previder/previder"
      version = "~> 1.0"
    }
  }
}

# The token can also be set with the PREVIDER_TOKEN environment variable.
provider "previder" {
  token = "<MY PREVIDER TOKEN>"
}
