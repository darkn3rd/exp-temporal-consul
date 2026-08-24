# This module has no cloud provider - it renders environment configuration
# to local files that Vagrant/Ansible consume. That rendering step is the
# reason Terragrunt/OpenTofu sits in front of the Ansible layer at all.

terraform {
  required_version = ">= 1.6"
  required_providers {
    local = {
      source  = "hashicorp/local"
      version = ">= 2.4"
    }
  }
}

locals {
  bootstrap_expect = length(var.node_ips)
  retry_join       = values(var.node_ips)
}

resource "local_file" "ansible_inventory" {
  filename = var.inventory_out
  content = templatefile("${path.module}/templates/inventory.ini.tpl", {
    node_ips = var.node_ips
  })
}

resource "local_file" "consul_group_vars" {
  filename = var.consul_vars_out
  content = templatefile("${path.module}/templates/consul-vars.json.tpl", {
    datacenter       = var.datacenter
    domain           = var.domain
    bootstrap_expect = local.bootstrap_expect
    retry_join       = local.retry_join
    kv_key           = var.kv_key
    kv_value         = var.kv_value
  })
}
