# -*- mode: ruby -*-
# vi: set ft=ruby :
#
# Three Linux VMs standing in for bare-metal hosts. Ansible (driven by
# Terragrunt-rendered environment config) does all the actual Consul/Vault
# installation and configuration - this file only boots the machines and
# makes sure python3 is present for the Ansible managed-node interpreter.

NODES = {
  "consul1" => "10.10.10.11",
  "consul2" => "10.10.10.12",
  "consul3" => "10.10.10.13",
}

Vagrant.configure("2") do |config|
  config.vm.box = "bento/ubuntu-22.04"

  NODES.each do |name, ip|
    config.vm.define name do |node|
      node.vm.hostname = name
      node.vm.network "private_network", ip: ip

      node.vm.provider "virtualbox" do |vb|
        vb.name = name
        vb.memory = 1024
        vb.cpus = 1
      end

      node.vm.provision "shell", inline: <<-SHELL
        set -euo pipefail
        apt-get update -y
        apt-get install -y python3 python3-apt openssl
      SHELL
    end
  end
end
