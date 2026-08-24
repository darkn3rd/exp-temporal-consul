[consul_cluster]
%{ for name, ip in node_ips ~}
${name} ansible_host=${ip} ansible_ssh_private_key_file=../.vagrant/machines/${name}/virtualbox/private_key
%{ endfor ~}

[consul_cluster:vars]
ansible_user=vagrant
ansible_python_interpreter=/usr/bin/python3
ansible_ssh_common_args='-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null'
