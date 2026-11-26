# Deploying the AgentGrid server

The server is one process with one SQLite database. Messages are kept in
memory, so run exactly one instance; a restart drops messages in progress.

## Standalone binary

```sh
make dashboard build
./dist/agentgrid-server admin create --username root --db_path /var/lib/agentgrid/agentgrid.db
./dist/agentgrid-server serve --listen_addr :8080 --db_path /var/lib/agentgrid/agentgrid.db
```

`admin create` prompts for the password, or reads it from standard input with
`--password_stdin`. Usernames are plain lowercase names, not e-mail addresses;
`general`, `admin`, `system`, `api`, `team`, and `project` are reserved.

Other commands: `migrate` applies database migrations (`serve` does it on
start), `backup --out FILE` writes a consistent snapshot, and `healthcheck`
probes a running server.

## Docker Compose

```sh
docker compose -f deploy/compose/compose.yaml up -d --build
docker compose -f deploy/compose/compose.yaml exec agentgrid-server \
  agentgrid-server admin create --username root
```

The server listens on host port `${AGENTGRID_PORT:-18080}`. The database is in
the `agentgrid-data` volume.

## Kubernetes

```sh
kubectl apply -k deploy/k8s
kubectl -n agentgrid exec -it deploy/agentgrid-server -- agentgrid-server admin create --username root
```

The manifests run one replica with the `Recreate` strategy (never two pods on
one database), a 1 GiB `ReadWriteOnce` claim, and a NodePort service on port
`31080`. SQLite needs local or block storage; do not use NFS. A cluster without
a StorageClass can bind the claim to `deploy/k8s/examples/hostpath-pv.yaml`.
`deploy/k8s/examples/alice-agent.yaml` shows a managed agent pod.

## HTTPS

Plain HTTP is fine on a trusted network. Elsewhere, serve HTTPS directly with
`--tls_cert_file` and `--tls_key_file`, or terminate TLS at a proxy and set
`--secure_cookies`. Clients trust a private CA with `agentgrid connect --ca_file`.

## Configuration

Every flag can also be set with an `AGENTGRID_<FLAG>` environment variable.

| Flag | Default | Meaning |
| --- | --- | --- |
| `listen_addr` | `:8080` | Listen address. |
| `db_path` | `agentgrid.db` | SQLite database file. |
| `tls_cert_file`, `tls_key_file` | | Serve HTTPS. |
| `secure_cookies` | `false` | Mark session cookies Secure behind an HTTPS proxy. |
| `session_ttl` | `168h` | Dashboard session lifetime. |
| `concurrency_per_agent` | `2` | Messages an agent runs at once. |
| `pending_per_agent` | `16` | Queued messages per agent before `queue_full`. |
| `message_timeout` / `max_message_timeout` | `5m` / `60m` | Default and largest message timeout. |
| `long_poll` | `20s` | Longest long poll. |
| `heartbeat_interval` / `offline_after` | `15s` / `45s` | Client heartbeat and offline threshold. |
| `max_request_bytes` / `max_result_bytes` | `64KiB` / `1MiB` | Message and reply size limits. |
| `result_retention` / `result_budget_bytes` | `15m` / `64MiB` | How long, and in how much memory, finished messages stay queryable. |
| `log_level` | `info` | `debug`, `info`, `warn`, or `error`. |
