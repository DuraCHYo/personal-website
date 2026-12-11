# Ansible Role for deploying applications on VPS
## Run create all
```
ansible-playbook playbook.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```
## Run deploy app
```
ansible-playbook apps.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```
## Run deploy infra
```
ansible-playbook infrastructure.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```
