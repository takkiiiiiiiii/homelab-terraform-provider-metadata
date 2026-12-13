terraform {
  required_version = "= 1.17.3"
  required_providers {
    libvirt = {
      source  = "dmacvicar/libvirt"
      version = "= 0.9.9"
    }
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

variable "libvirt_uri" { type = string }
variable "bridge" { type = string }
# Dedicated writable qcow2 cloud image on the selected hypervisor.
variable "guest_disk_path" { type = string }
provider "libvirt" { uri = var.libvirt_uri }

resource "libvirt_domain" "dns01" {
  name        = metadata_instance.dns01.hostname
  description = "Metadata instance ${metadata_instance.dns01.id}"
  type        = "kvm"
  memory      = 1024
  memory_unit = "MiB"
  vcpu        = 1
  running     = true
  os = {
    type      = "hvm"
    type_arch = "x86_64"
    sm_bios   = { mode = "sysinfo" }
  }
  sys_info = [{
    smbios = { system = { entry = [{ name = "serial", value = metadata_instance.dns01.smbios_serial }] } }
  }]
  devices = {
    disks = [{
      device = "disk"
      driver = { name = "qemu", type = "qcow2" }
      source = { file = { file = var.guest_disk_path } }
      target = { dev = "vda", bus = "virtio" }
    }]
    interfaces = [{
      mac    = { address = metadata_instance.dns01.network_interfaces[0].mac_address }
      source = { bridge = { bridge = var.bridge } }
      model  = { type = "virtio" }
    }]
  }
}
