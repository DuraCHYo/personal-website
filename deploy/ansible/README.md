# Ansible Role for deploying applications on VPS

## Stacks

Two independent Docker Compose stacks are deployed to separate directories:

| Directory | Ansible role | Services |
|-----------|--------------|----------|
| `/opt/infrastructure` | `roles/infrastructure` | traefik, pihole, homepage, dockhand |
| `/opt/personal-website` | `roles/website` | website, webhook |

Both stacks attach containers to the shared external `proxy` Docker network, so
Traefik from the infrastructure stack routes traffic to the website container.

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

## Redeploy webhook

`roles/website` deploys an [adnanh/webhook](https://github.com/adnanh/webhook)
instance (the `webhook` service) with a single endpoint:

```
POST https://webhook.<root-domain>/hooks/redeploy-webhook
```

The endpoint is protected by an HMAC-SHA256 signature (`X-Hub-Signature-256`).
The shared secret is the vaulted `website_webhook_secret` variable, which is
passed to the container as the `WEBHOOK_SECRET` environment variable and read
by the hook through webhook's template support. The compose file is deployed
with `0600` permissions because it contains the secret. Use the same value as
the webhook `Secret` on the GitHub side.

The Release workflow triggers the endpoint through the `redeploy` job. Set the
repository secret `REDEPLOY_WEBHOOK_SECRET` to the same value; optionally set
the `SERVER_ROOT_DOMAIN` repository variable (it defaults to
`depishev.dpdns.org`). Alternatively, configure a GitHub repository webhook for
the `Release` event pointing to the same URL.

When triggered, the hook runs `/var/scripts/redeploy.sh`, which pulls
`ghcr.io/durachyo/personal-website:latest` and recreates only the `website`
container. The webhook container mounts the host Docker socket, so it is
privileged — keep the secret private and the endpoint protected.

To rotate the secret:

```
ansible-vault encrypt_string --vault-password-file=../../.vault_pass \
  --name 'website_webhook_secret' "$(openssl rand -hex 32)"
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
- `pihole.<root-domain>` — PiHole dashboard (built-in password auth)
- `docker.<root-domain>` — Dockhand dashboard (built-in password auth)
- `vmauth.<root-domain>` — VictoriaMetrics/VictoriaLogs query API and UI
  (vmauth Basic Auth, `vmauth_username` / vaulted `vmauth_password`):
  - `https://vmauth.<root-domain>/metrics/vmui/` — VictoriaMetrics UI
  - `https://vmauth.<root-domain>/metrics/api/v1/*` — VictoriaMetrics API
  - `https://vmauth.<root-domain>/logs/vmui/` — VictoriaLogs UI
  - `https://vmauth.<root-domain>/logs/select/logsql/*` — VictoriaLogs API
  - `/metrics/*` is routed to VictoriaMetrics, `/logs/*` to VictoriaLogs.
    Ingestion (`/insert/*`) is not exposed through Traefik.
- `webhook.<root-domain>` — redeploy webhook (HMAC-SHA256 protected, only
  `/hooks/redeploy-webhook`)

To change the Traefik dashboard basic auth credentials, generate a new password
hash and update the vaulted `traefik_dashboard_auth_users` variable:

```
HASH=$(htpasswd -nbB -C 12 admin 'new-password')
ansible-vault encrypt_string --vault-password-file=../../.vault_pass \
  --name 'traefik_dashboard_auth_users' "$HASH"
```
```Print encrypted password with ansible
ansible localhost -m debug -a "var=vmauth_password" \
-e @roles/infrastructure/defaults/main.yml \
--vault-password-file=../../.vault_pass
```
