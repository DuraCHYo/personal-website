# Ansible role for deploying applications on a VPS

The server runs two independent Docker Compose projects that share the external
`proxy` network:

| Stack      | Directory                       | Services                                              |
| ---------- | ------------------------------- | ----------------------------------------------------- |
| `services` | `/opt/personal-website/services` | traefik, pihole, homepage, dockhand, netdata, webhook |
| `website`  | `/opt/personal-website/website`  | website                                               |

Keeping the website in its own project means a redeploy only recreates the
`website` container and never restarts the proxy or DNS.

## Run

```
# Everything: server hardening + services + website
ansible-playbook playbook.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass

# Only the infrastructure services stack
ansible-playbook services.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass

# Only the website stack
ansible-playbook website.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass

# Only the OS level configuration (docker, fail2ban, wireguard)
ansible-playbook infrastructure.yaml -i inventory.yaml -u root -v --vault-password-file=../../.vault_pass
```

Shared variables (domain, stack directories) live in `group_vars/all.yml`.

The first run also stops and deletes the compose file of the old single-stack
layout (`/opt/personal-website/docker-compose.yml`). Set
`services_remove_legacy_stack: false` to keep it.

## Redeploy through webhook

`adnanh/webhook` runs in the `services` stack and listens on
`webhook.<root-domain>`. The hook is executed from CI:

```
POST https://webhook.depishev.dpdns.org/hooks/redeploy-webhook
X-Hub-Signature-256: sha256=<HMAC-SHA256 of the raw body>
body: {"action":"redeploy"}
```

- Hook definitions: `roles/services/templates/hooks.yaml.j2` →
  `/opt/personal-website/services/hooks.yaml`.
- Hook script: `roles/services/templates/redeploy.sh.j2` →
  `/opt/personal-website/services/scripts/redeploy.sh`. It pulls
  `ghcr.io/durachyo/personal-website:latest` and recreates only the `website`
  container (concurrent calls are serialized with a lock file).
- The image is `lwlook/webhook` — one of the prebuilt images listed in the
  adnanh/webhook README. It is the webhook binary on top of `docker:cli`, so the
  hook can run `docker compose` against the host. Note that it is a
  `linux/amd64` image only (webhook 2.8.1, Compose v2.27.1).

The HMAC secret is stored in the vault as `redeploy_webhook_secret`. The same
value must be set as the GitHub Actions secret `REDEPLOY_KEY`. To rotate it:

```
NEW=$(openssl rand -hex 32)
ansible-vault encrypt_string --vault-password-file=../../.vault_pass \
  --name 'redeploy_webhook_secret' "$NEW"
# put the result into roles/services/defaults/main.yml
# and update the REDEPLOY_KEY secret in the repository settings
```

Make sure a DNS record exists for `webhook.<root-domain>` (or a wildcard record
for the root domain).

The webhook container mounts the Docker socket and therefore has root-equivalent
access to the host. Keep the hook HMAC-protected and POST-only, and do not add
`pass-arguments-to-command` entries.

## Homepage

Homepage config is deployed from `roles/services/templates/homepage/` to `/etc/homepage`:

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
- `docker.<root-domain>` — Dockhand
- `pihole.<root-domain>` — Pi-hole
- `webhook.<root-domain>` — redeploy webhook

Netdata is not exposed publicly. Its card in Homepage links to Netdata Cloud
and shows a local widget with active warning/critical alarms. The widget is
served by the Homepage container through the Docker host gateway.

Make sure a DNS record exists for the new subdomains
(or a wildcard record for the root domain).

To change the Traefik dashboard basic auth credentials, generate a new password
hash and update the vaulted `traefik_dashboard_auth_users` variable:

```
HASH=$(htpasswd -nbB -C 12 admin 'new-password')
ansible-vault encrypt_string --vault-password-file=../../.vault_pass \
  --name 'traefik_dashboard_auth_users' "$HASH"
```
