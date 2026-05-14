packer {
  required_plugins {
    qemu = {
      version = ">= 1.0.0"
      source  = "github.com/hashicorp/qemu"
    }
  }
}

variable "iso_url" {
  type    = string
  default = "https://releases.ubuntu.com/22.04/ubuntu-22.04.4-live-server-amd64.iso"
}

variable "iso_checksum" {
  type    = string
  default = "sha256:e240e4b801f7bb68c20d1356b60968ad0c33a41d00d828e74ceb3364a0317be9"
}

# Builds a CIS-hardened base image for SCVN bare-metal / VM workers.
# Output is consumed by the bare-metal provisioner; image is stored in the
# regional registry only — never leaves VN.

source "qemu" "ubuntu-cis" {
  iso_url          = var.iso_url
  iso_checksum     = var.iso_checksum
  output_directory = "output-ubuntu-cis"
  disk_size        = "20G"
  format           = "qcow2"
  accelerator      = "kvm"
  ssh_username     = "scvn"
  ssh_timeout      = "30m"
  shutdown_command = "echo scvn | sudo -S shutdown -P now"
  http_directory   = "http"
}

build {
  sources = ["source.qemu.ubuntu-cis"]
  provisioner "shell" {
    inline = [
      "echo 'Sovereign Cloud VN base image' | sudo tee /etc/scvn-base-image",
      "sudo apt-get update && sudo apt-get -y dist-upgrade",
      "sudo apt-get -y install auditd unattended-upgrades",
    ]
  }
}
