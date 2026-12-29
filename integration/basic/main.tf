provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_instance" "invalid_type" {
  instance_type = "ecs.g6"
}

resource "alicloud_instance" "missing_period" {
  instance_type        = "ecs.g8i.large"
  instance_charge_type = "PrePaid"
}

resource "alicloud_oss_bucket" "invalid_name" {
  bucket = "My_Bucket"
}

resource "alicloud_security_group_rule" "invalid_protocol" {
  type              = "ingress"
  ip_protocol       = "https"
  security_group_id = "sg-example"
}

resource "alicloud_vswitch" "other_region" {
  zone_id = "cn-beijing-h"
}

# Reported only by rules that are off by default.
resource "alicloud_slb_load_balancer" "classic" {
  load_balancer_name = "classic"
}

resource "alicloud_instance" "previous_generation" {
  instance_type = "ecs.sn1ne.large"
}
