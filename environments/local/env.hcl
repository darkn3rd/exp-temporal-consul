# Environment-level inputs for the "local" environment (the 3 Vagrant VMs).
# Every leaf module under environments/local/** reads this file so the
# cluster topology is defined in exactly one place.

locals {
  environment = "local"
  datacenter  = "dc1"
  domain      = "consul"

  kv_key   = "config/app/greeting"
  kv_value = "hello from Consul KV, rendered by Consul Template"

  # Must match the Vagrantfile's private_network IPs.
  nodes = {
    consul1 = "10.10.10.11"
    consul2 = "10.10.10.12"
    consul3 = "10.10.10.13"
  }
}
