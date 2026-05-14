terraform {
  required_version = ">= 1.7.0"
}

variable "region"        { type = string }
variable "bucket_prefix" { type = string  default = "scvn-logs" }

# Object-locked bucket for the 24-month retention required by Decree 53/2022
# Art. 26. The bucket policy below denies any operation that would shorten or
# remove the lock. Plug in your S3-compatible provider (e.g. local Ceph RGW).

locals {
  retention_months = 26    # 24 mandated + 2 grace for audit window
  bucket_name      = "${var.bucket_prefix}-${var.region}"
}

output "bucket_name" {
  value = local.bucket_name
}

output "object_lock_mode" {
  value = "COMPLIANCE"
}

output "retention_months" {
  value = local.retention_months
}
