# exp-temporal-consul

A small, complete demo tying together Terragrunt/OpenTofu, Ansible, Consul
(TLS + gossip encryption + ACLs), Vault Agent, and a Temporal deployment
workflow — three "bare-metal" Linux hosts, provisioned once and driven
end-to-end.

## Architecture

```
Vagrant (3 VMs, private network)
   consul1 10.10.10.11   consul2 10.10.10.12   consul3 10.10.10.13
        |                       |                       |
        +----------- Consul server cluster (dc1) -------+
        TLS (openssl CA) + gossip encryption + ACLs (default deny)

Terragrunt/OpenTofu (environments/local/consul-cluster)
   renders ansible/inventory/hosts.ini + ansible/group_vars/generated.json
   from environments/local/env.hcl  --->  consumed by Ansible

Ansible (ansible/site.yml, roles/*)
   consul            - install + configure the 3-node cluster, TLS, gossip, ACLs
   consul_service_web / consul_service_api
                      - two demo services + Consul health checks
   consul_kv          - one non-secret setting written to Consul KV
   consul_template     - renders /etc/app/greeting.conf from that KV value
   vault              - Vault dev server + AppRole + a demo credential
   vault_agent        - Vault Agent auto-auth (AppRole) delivers a
                         short-lived credential to /etc/app/secret.env

Temporal (temporal/, Go SDK)
   DeployHostWorkflow: validate host -> run Ansible -> wait for Consul
   health -> retry transient failures -> pause for a signal on permanent
   failure -> compensate (Consul agent leave) if unrecoverable
```

## Prerequisites

Only Vagrant + VirtualBox and Go are needed on this machine; the rest
(Terragrunt, OpenTofu, Ansible, Consul, Vault, Temporal server) run either
inside the VMs or wherever you drive this from — most simply a Linux shell
or WSL, since Ansible does not run as a native Windows control node.

- [Vagrant](https://developer.hashicorp.com/vagrant) + VirtualBox (already
  installed on this machine)
- [Terragrunt](https://terragrunt.gruntwork.io/) and
  [OpenTofu](https://opentofu.org/)
- Ansible (`pip install ansible` on a Linux/WSL control node)
- Go 1.22+ (already installed) for the Temporal workflow
- The [Temporal CLI](https://docs.temporal.io/cli) (`temporal server
  start-dev`) or Docker, to run a local Temporal server

## Run it end-to-end

```bash
# 1. Boot the three "bare-metal" hosts
vagrant up

# 2. Render the environment config -> ansible/inventory/hosts.ini and
#    ansible/group_vars/generated.json
cd environments/local/consul-cluster
terragrunt init
terragrunt apply
cd ../../..

# 3. Install and configure Consul (TLS, gossip, ACLs), the two demo
#    services, Consul KV + Consul Template, and Vault + Vault Agent
cd ansible
ansible-playbook site.yml
cd ..

# 4. Verify Consul DNS resolves the demo services
dig @10.10.10.11 -p 8600 web.service.consul
dig @10.10.10.11 -p 8600 api.service.consul

# 5. Verify Consul KV / Consul Template rendered the setting
vagrant ssh consul1 -c 'cat /etc/app/greeting.conf'

# 6. Verify Vault Agent delivered a short-lived credential
vagrant ssh consul2 -c 'cat /etc/app/secret.env'

# 7. Run the Temporal workflow (see temporal/README.md for detail)
temporal server start-dev &
cd temporal
go run ./cmd/worker &
go run ./cmd/starter start consul2
```

If step 7's workflow logs that it is waiting on the `manual-intervention`
signal (because `ansible-playbook` failed permanently against that host),
resolve it with:

```bash
go run ./cmd/starter signal deploy-consul2 retry   # or: abort
```

## Notes on demo simplifications

- **Vault runs in `-dev` mode** with a fixed root token
  (`vault_dev_root_token` in `ansible/group_vars/consul_cluster.yml`). This
  is deliberately insecure and only appropriate for a throwaway demo.
- **Consul's plain HTTP API (port 8500) stays enabled** alongside HTTPS
  (8501), so the CLI/API calls this demo makes (ACL bootstrap, KV writes,
  Consul Template, DNS, the Temporal health-check activity) don't have to
  navigate the TLS trust chain. Real deployments should disable it.
- **One ACL policy** (`agent-policy`) grants write on all nodes/services/KV
  for simplicity. A production setup would split this per role.
- **The two demo services** are minimal stdlib-only Python HTTP servers —
  the point is exercising Consul's service registration, health checks, and
  DNS, not the services themselves.

## Repository layout

- `Vagrantfile` — the 3 VMs
- `terragrunt.hcl`, `environments/`, `modules/cluster-config/` — the
  Terragrunt/OpenTofu hierarchy that renders environment config for Ansible
- `ansible/` — the playbook and roles
- `temporal/` — the Go worker, starter CLI, workflow, and activities
