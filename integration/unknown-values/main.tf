variable "unset" {
  type = string
}

variable "secret" {
  type      = string
  default   = "My_Secret_Bucket"
  sensitive = true
}

data "alicloud_instance_types" "current" {
  cpu_core_count = 2
}

data "alicloud_zones" "current" {
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_instance" "unset_variable" {
  instance_type        = var.unset
  instance_charge_type = var.unset
}

resource "alicloud_instance" "null_value" {
  instance_type        = null
  instance_charge_type = null
}

resource "alicloud_instance" "data_source" {
  instance_type = data.alicloud_instance_types.current.instance_types[0].id
}

resource "alicloud_instance" "unknown_period" {
  instance_type        = "ecs.g8i.large"
  instance_charge_type = "PrePaid"
  period               = var.unset
}

resource "alicloud_oss_bucket" "sensitive_value" {
  bucket = var.secret
}

resource "alicloud_oss_bucket" "partly_unknown" {
  bucket = "My_Bucket_${var.unset}"
}

resource "alicloud_security_group_rule" "unset_variable" {
  type              = "ingress"
  ip_protocol       = var.unset
  security_group_id = "sg-example"
}

resource "alicloud_vswitch" "data_source" {
  zone_id = data.alicloud_zones.current.zones[0].id
}

resource "alicloud_ram_policy" "unknown_in_jsonencode" {
  policy_name = "example"
  policy_document = jsonencode({
    Version = "1"
    Statement = [{
      Action   = ["oss:GetObject"]
      Effect   = "Allow"
      Resource = [var.unset]
    }]
  })
}

# Reported, which shows that the plugin ran.
resource "alicloud_oss_bucket" "invalid_name" {
  bucket = "My_Bucket"
}
