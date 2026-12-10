# Ansible Role for deploying applications on VPS
## Run create all
```
ansible-playbook playbook.yaml -i inventory.yaml -u root -v --ask-vault-password
```
## Run deploy app
```
ansible-playbook apps.yaml -i inventory.yaml -u root -v --ask-vault-password
```
## Run deploy infra
```
ansible-playbook infrastructure.yaml -i inventory.yaml -u root -v --ask-vault-password
```
