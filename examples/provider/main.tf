terraform {
  required_version = "= 1.17.3"
  required_providers {
    metadata = {
      source  = "homelab.internal/takkiiiiiiiii/metadata"
      version = "= 0.1.0"
    }
  }
}
provider "metadata" {
  endpoint      = "http://127.0.0.1:18080"
  seed_endpoint = "http://192.168.100.15:8080"
  timeout       = 30
}
