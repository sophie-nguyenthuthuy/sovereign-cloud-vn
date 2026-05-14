terraform {
  required_version = ">= 1.7.0"

  backend "s3" {
    # State stored in VN-resident object storage. Endpoint must be a VN ASN.
    bucket                      = "scvn-tfstate-vn-hn-1"
    key                         = "envs/dc-hn/terraform.tfstate"
    region                      = "vn-hn-1"
    endpoint                    = "https://s3.vn-hn-1.scvn.local"
    force_path_style            = true
    skip_credentials_validation = true
    skip_region_validation      = true
    skip_metadata_api_check     = true
  }
}

locals {
  region = "vn-hn-1"
  metro  = "HN"
}

module "network" {
  source    = "../../modules/network"
  region    = local.region
  metro     = local.metro
  az_count  = 2
  vnnic_asn = 65001
}

module "observability" {
  source        = "../../modules/observability"
  region        = local.region
  bucket_prefix = "scvn-logs"
}

output "vpc_id" { value = module.network.vpc_id }
output "log_bucket" { value = module.observability.bucket_name }
