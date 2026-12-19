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

## Decoys and honeypots

### Network topology

There is no service literally named `honeynet`; the `decoy` Docker network is the honeynet segment. It isolates the external honeypots from the app and its internal backend network.

```mermaid
flowchart TB
    attacker(["Attacker / scanner"])

    subgraph host["Docker host — published ports bound to BIND_ADDR (default 127.0.0.1)"]
        subgraph edgeNet["edge network"]
            caddy["Caddy 2.11.9<br/>caddy-waf v0.4.15<br/>logs to /data/waf.json"]
            app["app :8080<br/>staff API + hidden decoy routes<br/>networks: edge, backend"]
        end

        subgraph backendNet["backend network (internal: true)"]
            migrate["migrate (one-shot)"]
            seed["seed (profile: tools)"]
            db[("SQLite /data/fort.db")]
        end

        subgraph honeynet["decoy network — honeynet segment"]
            cowrie["Cowrie 3.1.12<br/>SSH :2222 to 2222<br/>Telnet :2223 to 2223"]
            beelz["Beelzebub v3.10.2<br/>HTTP :8088 to 8080<br/>Redis :6379 to 6379<br/>MCP :8000 to 8000"]
        end
    end

    attacker -->|":80"| caddy
    attacker -->|":2222 / :2223"| cowrie
    attacker -->|":8088 / :6379 / :8000"| beelz

    caddy -->|"reverse_proxy app:8080"| app
    app --> db
    migrate --> db
    seed --> db

    classDef decoy fill:#ffe6cc,stroke:#d79b00,color:#000
    classDef real fill:#d5e8d4,stroke:#82b366,color:#000
    class cowrie,beelz decoy
    class caddy,app,migrate,seed,db real
```

- `caddy` joins only `edge`.
- `app` joins `edge` and `backend`.
- `migrate` and `seed` join only `backend`, which is internal.
- `cowrie` and `beelzebub` join only `decoy`, with `cap_drop: ALL`, `no-new-privileges`, 256 MB memory limits, and read-only filesystem flags for Cowrie.

### Built-in decoy endpoints

Hidden HTTP routes live in `internal/controller/restapi/v1/decoy`. They are marked `Hidden: true` in OpenAPI, record every hit in `decoy_hits`, and serve bait data seeded by the `seed` tool.

```mermaid
flowchart LR
    subgraph routes["Hidden decoy routes (tag: decoy)"]
        r1["POST /login<br/>decoy-login"]
        r2["POST /admin/query<br/>decoy-admin-query"]
        r3["GET /admin/users<br/>decoy-admin-users"]
        r4["GET /debug/env<br/>decoy-debug-env"]
        r5["GET /legacy/staff<br/>decoy-legacy-staff"]
    end

    req(["HTTP request via Caddy WAF"]) --> r1
    req --> r2
    req --> r3
    req --> r4
    req --> r5

    r1 --> h1["LoginHandler<br/>records hit"]
    r2 --> h2["AdminQueryHandler<br/>records hit"]
    r3 --> h3["ListUsersHandler<br/>records hit + reads"]
    r4 --> h4["GetConfigHandler<br/>records hit + reads"]
    r5 --> h5["ListLegacyStaffHandler<br/>records hit + reads"]

    h1 --> hits[("decoy_hits")]
    h2 --> hits
    h3 --> hits
    h4 --> hits
    h5 --> hits

    h3 --> users[("decoy_users")]
    h4 --> cfg[("decoy_config")]
    h5 --> legacy[("decoy_legacy_staff")]

    h1 -.->|"fake JWT, role admin"| s1["Session response"]
    h2 -.->|"near FROM syntax error"| s2["QueryResult response"]
    h3 -.->|"admin / deploy / backup"| s3["User list"]
    h4 -.->|"6 fake env vars"| s4["Config list"]
    h5 -.->|"Ada Bait / Ben Bait / Cy Bait"| s5["Legacy staff list"]
```

| Route | Method | Bait or response | Records hit |
|---|---|---|---|
| `/login` | POST | Fake session with hard-coded JWT and role `admin` | Yes |
| `/admin/query` | POST | Fake SQLite error `near "FROM": syntax error` | Yes |
| `/admin/users` | GET | Seeded users `admin`, `deploy`, `backup` | Yes |
| `/debug/env` | GET | Fake `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `SECRET_KEY`, `ADMIN_EMAIL`, `DEBUG` | Yes |
| `/legacy/staff` | GET | Seeded legacy staff `Ada Bait`, `Ben Bait`, `Cy Bait` | Yes |

Bait seed data lives in `internal/seed/decoy/decoy.go`; schemas live in `internal/app/migrations/versions/0002_decoy.up.sql`.

### External honeypots

```mermaid
flowchart TB
    subgraph cowrieProfile["profile: cowrie — Cowrie 3.1.12 (network: decoy)"]
        ssh["SSH honeypot<br/>host :2222 to container :2222"]
        telnet["Telnet honeypot<br/>host :2223 to container :2223"]
    end

    subgraph beelzProfile["profile: beelzebub — Beelzebub v3.10.2 (network: decoy)"]
        httpBait["HTTP decoy<br/>host :8088 to :8080<br/>always 401 Basic Auth, Server: Apache"]
        redisBait["Redis decoy<br/>host :6379 to :6379<br/>PING to +PONG, AUTH error, INFO claims Redis 7.0.12"]
        mcpBait["MCP honeypot<br/>host :8000 to :8000<br/>tool user-account-manager returns fake admin details"]
    end

    classDef hot fill:#ffe6cc,stroke:#d79b00,color:#000
    class ssh,telnet,httpBait,redisBait,mcpBait hot
```

- Cowrie config: `cowrie` service in `docker-compose.yml`, with `COWRIE_TELNET_ENABLED: yes`.
- Beelzebub services: `beelzebub/configurations/services/http-8080.yaml`, `tcp-6379-redis.yaml`, `mcp-8000.yaml`.
- Beelzebub global config: `beelzebub/configurations/beelzebub.yaml`, with cloud, Prometheus, and MCP deploy disabled.

### Summary

| Category | What exists | Location |
|---|---|---|
| App-level decoys | 5 hidden HTTP routes returning fake auth, users, config, SQL error, and legacy staff | `internal/controller/restapi/v1/decoy/` |
| Hit tracking | `decoy_hits` stores endpoint, method, client IP, user agent, username, and timestamp | `decoy_hits` |
| External honeypot | Cowrie SSH and Telnet, profile `cowrie` | `docker-compose.yml` |
| External honeypot | Beelzebub HTTP, Redis, and MCP, profile `beelzebub` | `docker-compose.yml`, `beelzebub/configurations/` |
| Honeynet segment | Isolated `decoy` network containing only Cowrie and Beelzebub | `docker-compose.yml` |
| Front protection | Caddy WAF `v0.4.15` in front of the app, WAF log at `/data/waf.json` | `caddy/Caddyfile`, `caddy/Dockerfile` |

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
