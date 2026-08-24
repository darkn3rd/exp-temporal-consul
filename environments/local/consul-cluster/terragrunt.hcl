include "root" {
  path = find_in_parent_folders("terragrunt.hcl")
}

locals {
  env = read_terragrunt_config(find_in_parent_folders("env.hcl"))
}

terraform {
  source = "${get_terragrunt_dir()}/../../../modules/cluster-config"
}

inputs = {
  datacenter = local.env.locals.datacenter
  domain     = local.env.locals.domain
  node_ips   = local.env.locals.nodes
  kv_key     = local.env.locals.kv_key
  kv_value   = local.env.locals.kv_value

  # Terragrunt/OpenTofu is the source of truth for environment config; this
  # apply is what actually produces the Ansible inventory and the generated
  # group_vars file that the consul role reads.
  inventory_out   = "${get_terragrunt_dir()}/../../../ansible/inventory/hosts.ini"
  consul_vars_out = "${get_terragrunt_dir()}/../../../ansible/group_vars/generated.json"
}
