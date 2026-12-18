# Falsefloor

Go staff board API with hidden decoy HTTP endpoints, SQLite storage, and a Docker Compose stack with Caddy and optional external honeypots.

## Stack

- `app` serves `/staff`, `/docs`, `/openapi.json`, `/healthz`, and hidden decoy routes.
- `migrate` applies ant migrations before the app starts.
- `seed` loads staff and decoy data when run.
- `caddy` terminates HTTP on localhost and fronts the app with caddy-waf.
- `cowrie` is an optional SSH/Telnet honeypot profile.
- `beelzebub` is an optional HTTP/Redis/MCP decoy profile.
- SQLite lives in the `app_data` volume at `/data/fort.db`.

## Run

```bash
cp .env.example .env
make up
make seed
```

Open http://localhost/healthz or http://localhost/staff.

Seed directly with:

```bash
docker compose --profile tools run --rm seed
```

## Optional honeypots

```bash
make up-cowrie
ssh -p 2222 root@localhost
telnet localhost 2223
```

```bash
make up-beelzebub
curl -i http://localhost:8088/
redis-cli -p 6379 ping
```

Beelzebub also exposes the MCP bait service on localhost port 8000.

## Stop

```bash
make down
```

Remove local data as well:

```bash
docker compose --profile tools --profile cowrie --profile beelzebub down -v --remove-orphans
```

## Safety

All published ports bind `127.0.0.1` by default through `BIND_ADDR`. Set `BIND_ADDR=0.0.0.0` only on an isolated decoy host. Keep external honeypots off networks that can reach real data or secrets.
