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
data "metadata_hypervisor" "host" { name = "vm-host" }
data "metadata_network" "lan" { name = "home-lan" }
data "metadata_ip_addresses" "lan" { network_id = data.metadata_network.lan.id }
data "metadata_ssh_key" "operator" { name = "operator" }
