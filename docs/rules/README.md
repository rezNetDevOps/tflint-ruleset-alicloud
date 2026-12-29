# Rules

## Possible Errors

These rules warn of possible errors that can occur at `terraform apply`.

|Rule|Severity|Enabled by default|
| --- | --- | --- |
|[alicloud_instance_invalid_instance_type_format](alicloud_instance_invalid_instance_type_format.md)|ERROR|yes|
|[alicloud_instance_prepaid_missing_period](alicloud_instance_prepaid_missing_period.md)|ERROR|yes|
|[alicloud_oss_bucket_invalid_name](alicloud_oss_bucket_invalid_name.md)|ERROR|yes|
|[alicloud_ram_policy_too_long](alicloud_ram_policy_too_long.md)|ERROR|yes|
|[alicloud_security_group_rule_invalid_ip_protocol](alicloud_security_group_rule_invalid_ip_protocol.md)|ERROR|yes|
|[alicloud_vswitch_invalid_zone_id_format](alicloud_vswitch_invalid_zone_id_format.md)|ERROR|yes|

## Best Practices

These rules enforce best practices.

|Rule|Severity|Enabled by default|
| --- | --- | --- |
|[alicloud_instance_previous_generation_type](alicloud_instance_previous_generation_type.md)|WARNING|no|
|[alicloud_provider_legacy_source](alicloud_provider_legacy_source.md)|NOTICE|no|
|[alicloud_resource_missing_tags](alicloud_resource_missing_tags.md)|NOTICE|no|
|[alicloud_slb_load_balancer_deprecated](alicloud_slb_load_balancer_deprecated.md)|NOTICE|no|
