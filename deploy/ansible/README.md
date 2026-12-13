# Ansible Role for deploying applications on VPS

## Stacks

Two independent Docker Compose stacks are deployed to separate directories:

| Directory | Ansible role | Services |
|-----------|--------------|----------|
| `/opt/infrastructure` | `roles/infrastructure` | traefik, pihole, homepage, dockhand, netdata |
| `/opt/personal-website` | `roles/website` | website |

Both stacks attach containers to the shared external `proxy` Docker network, so
Traefik from the infrastructure stack routes traffic to the website container.

### Migration from the single combined stack

The previous setup deployed all services (including the website) from one file in
`/opt/personal-website`. Because containers have fixed `container_name`s, the old
stack must be stopped once before the first deploy of the split stacks:

```
ssh root@depishev.dpdns.org 'cd /opt/personal-website && docker compose down --remove-orphans'
```

After that, run `infrastructure.yaml` (creates `/opt/infrastructure`) and then
`website.yaml`. All state lives in host bind mounts, so no data is lost.

## Run create all
```
ansible-playbook playbook.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```
## Run deploy website
```
ansible-playbook website.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```
## Run deploy infra
```
ansible-playbook infrastructure.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```

## Homepage

Homepage config is deployed from `roles/apps/templates/homepage/` to `/etc/homepage`:

- `settings.yaml` — layout, theme, language
- `services.yaml` — service groups and widgets
- `widgets.yaml` — information widgets (logo, resources, clock, weather, search)
- `bookmarks.yaml` — bookmark groups
- `docker.yaml` — local Docker socket integration
- `custom.css` — custom styles

The Pi-hole and Dockhand widgets read credentials from Homepage environment
variables (`HOMEPAGE_VAR_PIHOLE_PASSWORD`, `HOMEPAGE_VAR_DOCKHAND_API_KEY`),
which are rendered from the vaulted `pihole_webserver_api_password` and
`dockhand_api_key` variables. If the Dockhand token is revoked, create a new
one in Dockhand (Settings → API tokens) and update `dockhand_api_key`.

Subdomains exposed through Traefik:

- `home.<root-domain>` — Homepage (built-in password auth)
- `traefik.<root-domain>` — Traefik dashboard (HTTP basic auth)

Netdata is not exposed publicly. Its card in Homepage links to Netdata Cloud
and shows a local widget with active warning/critical alarms. The widget is
served by the Homepage container through the Docker host gateway.

Make sure a DNS record exists for the new `traefik` subdomain
(or a wildcard record for the root domain).

To change the Traefik dashboard basic auth credentials, generate a new password
hash and update the vaulted `traefik_dashboard_auth_users` variable:

```
HASH=$(htpasswd -nbB -C 12 admin 'new-password')
ansible-vault encrypt_string --vault-password-file=../../.vault_pass \
  --name 'traefik_dashboard_auth_users' "$HASH"
```
