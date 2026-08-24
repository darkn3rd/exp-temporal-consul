#!/usr/bin/env bash
# Generates a self-signed CA and one server certificate per Consul node for
# consul's `tls { defaults { ... } }` stanza. Idempotent: re-running skips
# any certificate that already exists, so repeated `ansible-playbook` runs
# reuse the same CA instead of rotating it every time.
#
# Usage: gen-certs.sh <output_dir> <datacenter> <comma_separated_hostnames>
set -euo pipefail

out_dir="$1"
datacenter="$2"
IFS=',' read -r -a hosts <<< "$3"

mkdir -p "$out_dir"
cd "$out_dir"

if [ ! -f consul-agent-ca-key.pem ]; then
  openssl genrsa -out consul-agent-ca-key.pem 4096
  openssl req -x509 -new -nodes -key consul-agent-ca-key.pem -sha256 -days 3650 \
    -subj "/CN=Consul Agent CA" -out consul-agent-ca.pem
fi

for host in "${hosts[@]}"; do
  cert_name="${datacenter}-server-${host}"
  if [ -f "${cert_name}.pem" ]; then
    continue
  fi

  openssl genrsa -out "${cert_name}-key.pem" 2048

  cat > "${cert_name}.cnf" <<EOF
[req]
distinguished_name = req_distinguished_name
req_extensions = v3_req
prompt = no

[req_distinguished_name]
CN = server.${datacenter}.consul

[v3_req]
keyUsage = critical, digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth, clientAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = server.${datacenter}.consul
DNS.2 = localhost
DNS.3 = ${host}
DNS.4 = ${host}.node.${datacenter}.consul
IP.1 = 127.0.0.1
EOF

  openssl req -new -key "${cert_name}-key.pem" -out "${cert_name}.csr" -config "${cert_name}.cnf"

  openssl x509 -req -in "${cert_name}.csr" \
    -CA consul-agent-ca.pem -CAkey consul-agent-ca-key.pem -CAcreateserial \
    -out "${cert_name}.pem" -days 825 -sha256 \
    -extfile "${cert_name}.cnf" -extensions v3_req

  rm -f "${cert_name}.csr" "${cert_name}.cnf"
done
