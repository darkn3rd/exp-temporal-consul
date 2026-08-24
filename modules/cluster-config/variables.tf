variable "datacenter" {
  type        = string
  description = "Consul datacenter name"
}

variable "domain" {
  type        = string
  description = "Consul DNS domain"
}

variable "node_ips" {
  type        = map(string)
  description = "Map of hostname to private IP address for each Consul cluster node"
}

variable "kv_key" {
  type        = string
  description = "Non-secret Consul KV key written by the consul_kv Ansible role"
}

variable "kv_value" {
  type        = string
  description = "Value stored at kv_key"
}

variable "inventory_out" {
  type        = string
  description = "Path to write the rendered Ansible inventory file"
}

variable "consul_vars_out" {
  type        = string
  description = "Path to write the rendered Consul cluster group_vars file"
}
