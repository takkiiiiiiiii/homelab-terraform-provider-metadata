terraform {
  required_version = "= 1.17.3"
  required_providers {
    random = {
      source  = "hashicorp/random"
      version = "= 3.7.2"
    }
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

resource "random_uuid" "dns01" {}
resource "random_id" "dns01_token" { byte_length = 32 }
data "metadata_hypervisor" "vm_host" { name = "vm-host" }
data "metadata_network" "home_lan" { name = "home-lan" }
variable "public_key" { type = string }
resource "metadata_ssh_key" "operator" {
  name       = "dns-operator"
  public_key = trimspace(var.public_key)
}
resource "metadata_instance" "dns01" {
  id            = random_uuid.dns01.result
  hostname      = "dns01"
  hypervisor_id = data.metadata_hypervisor.vm_host.id

  role        = "dns"
  environment = "home"
  description = "Primary DNS Server"

  metadata_token = random_id.dns01_token.hex

  network_interfaces = [{
    name        = "nic0"
    network_id  = data.metadata_network.home_lan.id
    mac_address = "52:54:00:00:02:01"

    ip_addresses = [
      "192.168.100.11"
    ]
  }]

  ssh_key_ids = [
    metadata_ssh_key.operator.id
  ]

  cloud_config = {
    username       = "yudai"
    timezone       = "Asia/Tokyo"
    ssh_pwauth     = false
    disable_root   = true
    sudo_nopasswd  = true
    package_update = true
    packages       = ["bind9"]
  }
}
