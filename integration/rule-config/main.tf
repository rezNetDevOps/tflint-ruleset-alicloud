terraform {
  required_providers {
    alicloud = {
      source = "hashicorp/alicloud"
    }
  }
}

resource "alicloud_instance" "previous_generation" {
  instance_type = "ecs.sn1ne.large"

  tags = {
    Environment = "test"
    Owner       = "network"
  }
}

resource "alicloud_instance" "missing_owner" {
  instance_type = "ecs.g8i.large"

  tags = {
    Environment = "test"
  }
}

resource "alicloud_slb_load_balancer" "classic" {
  load_balancer_name = "classic"

  tags = {
    Environment = "test"
    Owner       = "network"
  }
}

# Excluded from the tags rule.
resource "alicloud_vpc" "untagged" {
  vpc_name = "untagged"
}

# The bucket name rule is turned off.
resource "alicloud_oss_bucket" "invalid_name" {
  bucket = "My_Bucket"

  tags = {
    Environment = "test"
    Owner       = "network"
  }
}
