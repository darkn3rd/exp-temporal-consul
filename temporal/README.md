# Temporal workflow

`DeployHostWorkflow` orchestrates a per-host deployment:

1. `ValidateHost` - confirms the hostname resolves. Not retried; a bad
   hostname is a mistake, not a transient failure.
2. `RunAnsiblePlaybook` - runs `ansible-playbook site.yml -l <host>` from
   `../ansible`. Temporal retries this automatically (up to 3 attempts,
   exponential backoff) unless the activity reports a `PermanentDeployError`
   (any ansible-playbook failure other than "host unreachable"), which stops
   retries immediately.
3. If the deployment did not succeed after retries, the workflow **pauses**
   on the `manual-intervention` signal until an operator sends `retry` or
   `abort` via the `starter` CLI.
4. `WaitForConsulHealth` - polls `http://<host>:8500/v1/health/node/<host>`
   until every check reports `passing`, retrying with backoff.
5. If deployment or health-wait cannot be recovered, `CompensateDeployment`
   asks the host's Consul agent to leave the cluster (`PUT /v1/agent/leave`)
   so the failed node stops appearing as healthy - the workflow's
   compensating action.

## Prerequisites

- A running Temporal server. Not installed on this machine; easiest options:
  - `temporal server start-dev` (the Temporal CLI), or
  - `docker compose -f https://raw.githubusercontent.com/temporalio/docker-compose/main/docker-compose.yml up`
- The `ansible/` directory one level up, with `site.yml` runnable against
  hosts the worker machine can resolve (e.g. run the worker on a machine
  with Consul DNS configured as a resolver, or with `/etc/hosts` entries for
  `consul1`/`consul2`/`consul3`).
- `ansible-playbook` on the `PATH` of the machine running the worker.

## Run it

```bash
go build ./...
go vet ./...

# terminal 1
go run ./cmd/worker

# terminal 2 - kick off a deployment
go run ./cmd/starter start consul2

# if the workflow logs that it's waiting on manual-intervention:
go run ./cmd/starter signal deploy-consul2 retry
# or
go run ./cmd/starter signal deploy-consul2 abort
```

Watch progress in the Temporal Web UI (defaults to http://localhost:8233
with `temporal server start-dev`).
