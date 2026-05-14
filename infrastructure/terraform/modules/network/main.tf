terraform {
  required_version = ">= 1.7.0"
}

variable "region" {
  description = "VN region code, e.g. vn-hn-1, vn-hcm-1"
  type        = string
  validation {
    condition     = can(regex("^vn-(hn|hcm|dn)-[0-9]+$", var.region))
    error_message = "region must match ^vn-(hn|hcm|dn)-[0-9]+$ — placement outside VN territory is prohibited by Decree 53/2022 Art. 26.2."
  }
}

variable "metro" {
  description = "Metro code (HN, HCM, DN)"
  type        = string
}

variable "az_count" {
  type    = number
  default = 2
  validation {
    condition     = var.az_count >= 1 && var.az_count <= 3
    error_message = "az_count must be between 1 and 3"
  }
}

variable "vnnic_asn" {
  description = "BGP ASN assigned by VNNIC; prefixes must be announced only by VN ASNs."
  type        = number
}

variable "egress_allow_geo" {
  description = "Allowed GeoIP countries for egress. Must be ['VN'] unless tenant opted-in."
  type        = list(string)
  default     = ["VN"]
}

output "vpc_id" {
  value = "scvn-${var.region}-vpc"
}

# Resources (stubs — wire to your actual provider, e.g. local VMware NSX-T,
# OpenStack Neutron, or MetalLB-on-bare-metal).
#
# This module is intentionally provider-agnostic at this scaffold stage. A
# concrete provider implementation should be added under
# modules/network-providers/<provider>.
