plugin "terraform" {
  enabled = false
}

plugin "alicloud" {
  enabled = true
}

rule "alicloud_instance_previous_generation_type" {
  enabled = true
}

rule "alicloud_provider_legacy_source" {
  enabled = true
}

rule "alicloud_resource_missing_tags" {
  enabled = true
  tags    = ["Environment", "Owner"]
  exclude = ["alicloud_vpc"]
}

rule "alicloud_slb_load_balancer_deprecated" {
  enabled = true
}

rule "alicloud_oss_bucket_invalid_name" {
  enabled = false
}
