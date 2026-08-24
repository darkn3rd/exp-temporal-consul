output "inventory_path" {
  value = local_file.ansible_inventory.filename
}

output "consul_vars_path" {
  value = local_file.consul_group_vars.filename
}

output "bootstrap_expect" {
  value = local.bootstrap_expect
}
