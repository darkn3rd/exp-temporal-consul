# Root Terragrunt config. There is no cloud provider in this demo - state is
# kept as a local file per environment, and this file exists mainly so every
# leaf `terragrunt.hcl` can `include` it and share the same backend setup.

generate "backend" {
  path      = "backend.tf"
  if_exists = "overwrite"
  contents  = <<EOF
terraform {
  backend "local" {
    path = "${path_relative_to_include()}/terraform.tfstate"
  }
}
EOF
}
