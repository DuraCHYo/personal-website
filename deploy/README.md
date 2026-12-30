# Инфраструктура

Кластер k3s на VPS: основной узел `server` и опциональные worker-узлы `agent`.
Состояние кластера описано в этом репозитории и поддерживается Flux. Ansible
используется для первичной настройки узлов, установки k3s и Flux. Поддерживаются
дистрибутивы на базе dnf (Fedora/RHEL) и apt (Debian/Ubuntu).

## Структура

```
deploy/
  ansible/                    # настройка хоста, установка k3s и Flux
    playbook.yaml
    inventory.yaml            # server — control-plane, agent — worker-ноды
    group_vars/all.yml        # зашифрованный Ansible Vault приватный ключ SOPS
    roles/server/             # SSH, fail2ban, IPv6 forwarding, WireGuard
    roles/k3s/                # установка k3s server/agent (Traefik и servicelb отключены)
    roles/flux/               # контроллеры Flux, секрет sops-age, синхронизация с Git
  k8s/
    clusters/prod/            # точка входа Flux: Kustomization-ы
      flux-system/            # манифест установки Flux и GitRepository
      infrastructure.yaml     # cert-manager и traefik (Helm)
      infrastructure-config.yaml  # ClusterIssuer, дашборд Traefik
      monitoring.yaml
      apps.yaml
    infrastructure/           # namespaces, HelmRepository, HelmRelease
    infrastructure-config/    # ClusterIssuer, маршрут и сертификат дашборда Traefik
    monitoring/               # victoriametrics, victorialogs, vmauth,
                              # otel-collector, node-exporter
    apps/                     # pihole, website
```

## Namespace-ы

| Namespace | Ресурсы |
|-----------|---------|
| `flux-system` | Контроллеры Flux, GitRepository, Kustomization-ы, секрет `sops-age` |
| `cert-manager` | cert-manager |
| `traefik` | Ingress-контроллер Traefik и дашборд |
| `monitoring` | VictoriaMetrics, VictoriaLogs, vmauth, OTel Collector, node-exporter |
| `pihole` | Pi-hole (hostPort 53 tcp/udp, PVC `/etc/pihole`) |
| `website` | Личный сайт |

## Публичные адреса

Сертификаты выпускает cert-manager (Let's Encrypt, HTTP-01 через Traefik).

- `depishev.dpdns.org` — сайт
- `pihole.depishev.dpdns.org` — Pi-hole (`/` перенаправляется на `/admin/`)
- `traefik.depishev.dpdns.org` — дашборд Traefik (basic auth)
- `vmauth.depishev.dpdns.org` — UI/API VictoriaMetrics и VictoriaLogs (basic auth vmauth)

OTLP-приём доступен только внутри кластера:
`otel-collector.monitoring.svc.cluster.local:4317`.

## Первичная установка

На компьютере, откуда запускается Ansible, нужны `ansible`, `sops`, `age`
и файл `.vault_pass` в корне репозитория.

```sh
cd deploy/ansible
ansible-playbook playbook.yaml -i inventory.yaml -u root -v \
  --vault-password-file=../../.vault_pass
```

Playbook настраивает сервер, устанавливает k3s, применяет манифест Flux из
`deploy/k8s/clusters/prod/flux-system/gotk-components.yaml`, создаёт секрет
`sops-age` в namespace `flux-system` и применяет `gotk-sync.yaml`. После этого
Flux сам забирает репозиторий по HTTPS и приводит кластер к описанному
состоянию.

Проверка синхронизации:

```sh
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
kubectl -n flux-system get gitrepositories,kustomizations
kubectl get pods -A
```

## Добавление worker-нод

Сейчас поддерживается добавление worker-нод (`k3s_role: agent`). Основной
узел остаётся единственным control-plane; дополнительные server-ноды
потребовали бы перехода на etcd/HA.

1. Добавьте хост в группу `agent` в `inventory.yaml`:

   ```yaml
   all:
     children:
       server:
         hosts:
           depishev.dpdns.org: {}
       agent:
         hosts:
           node2:
             ansible_host: 203.0.113.20
   ```

2. Перечислите IP-адреса/CIDR всех узлов кластера в
   `k3s_cluster_node_cidrs` (например, в `group_vars/all.yml`), чтобы firewalld
   на каждом узле открыл порты кластера (6443, 10250, 8472, 2379/2380) только
   доверенным узлам:

   ```yaml
   k3s_cluster_node_cidrs:
     - 203.0.113.10/32   # основной server
     - 203.0.113.20/32   # agent node2
   ```

3. Запустите playbook целиком: он обновит firewall на основном узле, скопирует
   `kiri` и настроит k3s-agent на новых нодах. Токен кластера берётся с
   основного узла автоматически (его можно переопределить переменной
   `k3s_cluster_token`).

   ```sh
   cd deploy/ansible
   ansible-playbook playbook.yaml -i inventory.yaml -u root -v \
     --vault-password-file=../../.vault_pass
   ```

Проверьте, что нода появилась в кластере:

```sh
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
kubectl get nodes -o wide
```

На каждой ноде также настраиваются базовый хост (`server`) и контейнерный
рантайм Kiri. Flux и kubeconfig устанавливаются только на `server`.

## Секреты (SOPS + age)

Секреты хранятся в репозитории зашифрованными в файлах `secret.sops.yaml`.
Flux расшифровывает их в кластере секретом `sops-age`, который создаётся из
переменной `flux_sops_age_private_key` в `group_vars/all.yml` (зашифрована
Ansible Vault).

Чтобы редактировать секреты локально, один раз достаньте age-ключ и сохраните
его для `sops`:

```sh
# Достаём приватный ключ из Ansible Vault (в выводе будет только строка AGE-SECRET-KEY-1...)
cd deploy/ansible
ansible localhost -m debug \
  -a "var=flux_sops_age_private_key" \
  -e @group_vars/all.yml --vault-password-file=../../.vault_pass

# Сохраните строку AGE-SECRET-KEY-1... в ~/.config/sops/age/keys.txt
# и выставьте права 0600.
```

После этого любой секрет можно править командой:

```sh
sops deploy/k8s/apps/website/secret.sops.yaml
```

Публичный ключ для шифрования указан в `.sops.yaml`. В каждом Flux
Kustomization включено поле `decryption`

## Заметки

- Pi-hole и Traefik занимают порты хоста 53/80/443 через `hostPort`, реплика
  одна. Для обновлений у Traefik задано `maxSurge: 0`, у Pi-hole стратегия
  `Recreate`, чтобы поды не блокировали друг другу порты.
- Хранилище — стандартный провижинер k3s `local-path`. PVC привязаны к узлу.
- Роль `k3s` настраивает `server` или `agent` в зависимости от переменной
  `k3s_role` (в playbook для группы `agent` она равна `agent`). Agent-нода
  подключается к `https://<k3s_server_host>:6443` и получает токен из
  `/var/lib/rancher/k3s/server/node-token` на основном узле.
- Контейнерный рантайм — Kiri Lite (`/run/kiri/cri.sock`), роль `k3s` ставит
  его, включает `kiri node enable --yes`, прописывает в `/etc/kiri/cri.toml`
  CNI-пути k3s (`cni_conf_dir = "/var/lib/rancher/k3s/agent/etc/cni/net.d"`,
  `cni_bin_dirs = "/var/lib/rancher/k3s/data/current/bin:/opt/cni/bin"`) и
  запускает k3s с `--container-runtime-endpoint=unix:///run/kiri/cri.sock`.
- node-exporter запущен как DaemonSet с `hostPID` и корнем хоста, смонтированным
  только для чтения в `/host`. VictoriaMetrics через Kubernetes SD (`role: pod`)
  находит поды node-exporter в namespace `monitoring` и скрейпит их по pod IP
  (`:9100`), а имя ноды кладёт в label `node`; для этого ему выданы RBAC-права
  на чтение `pods`.
- Роль `k3s` устанавливает и включает firewalld с зоной `public` по умолчанию.
  Наружу открыты только 22/tcp, 80/tcp, 443/tcp, 53/tcp и 53/udp (и
  51820/udp при включённом WireGuard). Сети подов и сервисов добавлены в
  trusted-зону. Порты 6443, 10250, 8472, 2379 и 2380 явно закрыты
  rich-правилами `drop` для IPv4 и IPv6.
- CoreDNS не должен использовать Pi-hole как upstream, иначе возможна петля
  DNS. `systemd-resolved` на хосте отключается ролью `server`.
- `FTLCONF_webserver_api_trustedProxies` в `apps/pihole/deployment.yaml` равен
  pod-CIDR k3s (`10.42.0.0/16`).
