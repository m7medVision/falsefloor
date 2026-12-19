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

## Real app without external honeypots

The default stack works without Cowrie or Beelzebub. `make up` starts only `migrate`, `app`, and `caddy`; `seed` is optional through the `tools` profile, and the honeypot services stay off because `cowrie` and `beelzebub` are behind separate Compose profiles. The hidden decoy HTTP routes are compiled into `app` and stay available, but the external honeypot containers are not part of the normal app runtime.

```mermaid
flowchart TB
    client(["HTTP client"])

    subgraph stack["default stack: migrate, app, caddy"]
        caddy["caddy :80<br/>caddy-waf + reverse_proxy"]
        app["app :8080<br/>Go HTTP server built with Huma"]
        db[("SQLite /data/fort.db")]
        migrate["migrate (one-shot)"]
    end

    seed["seed (profile: tools, run on demand)"]

    client -->|"http://localhost"| caddy
    caddy -->|"reverse_proxy app:8080"| app
    app --> db
    migrate -->|"schema migrations"| db
    seed -->|"staff and decoy seed data"| db

    subgraph routes["app routes"]
        health["GET /healthz"]
        docs["GET /docs and /openapi.json<br/>when DOCS_ENABLED=true"]
        staff["/staff API<br/>staff domain"]
        bait["hidden decoy routes<br/>decoy domain"]
    end

    app --> health
    app --> docs
    app --> staff
    app --> bait
```

### Startup flow

1. `migrate` runs once, applies the migrations in `internal/app/migrations`, and exits.
2. `app` starts after `migrate` completes successfully. It opens SQLite at `/data/fort.db`, registers the staff module and the decoy module, and serves HTTP on `:8080`.
3. `caddy` starts after the app healthcheck passes and proxies localhost port `80` to `app:8080` through caddy-waf.
4. `seed` runs only when invoked with `make seed`. It loads Ada North, Ben West, and Cy East into the `staff` table, plus the decoy bait tables.

### Request path

`internal/app` is the only package that wires the staff and decoy domains. Each request passes through a REST adapter, a use case, and a persistent repo backed by SQLite JSON documents.

```mermaid
flowchart LR
    req(["HTTP request"]) --> rest["REST adapter<br/>internal/controller/restapi/v1/staff"]
    rest --> uc["use cases<br/>internal/usecase/staff"]
    uc --> entity["staff entity<br/>validation and state rules"]
    uc --> repo["persistent repo<br/>internal/repo/persistent/staff"]
    repo --> table[("SQLite staff table<br/>one JSON document per row")]
```

### Staff lifecycle

New staff starts on `probation`. Only a person on probation can be confirmed, only an active person can leave, and a person who has left is read-only. Every edit, confirm, or leave requires the current `version`; the repo increments it on save and returns `409 conflict` when the version is stale.

```mermaid
stateDiagram-v2
    [*] --> probation: POST /staff
    probation --> active: POST /staff/{id}/confirm
    active --> left: POST /staff/{id}/leave
    probation --> probation: PATCH /staff/{id}
    active --> active: PATCH /staff/{id}
    note right of left: read only
```

### Real app endpoints

| Endpoint | Method | Behavior |
|---|---|---|
| `/healthz` | GET | Returns `200` when the HTTP server is up |
| `/staff` | GET | Lists staff, or filters by `name` or `role` with `?q=` |
| `/staff/{id}` | GET | Returns one staff record, or `404` |
| `/staff` | POST | Creates a record on `probation`, returns `201` |
| `/staff/{id}` | PATCH | Edits `role` and `note` for probation or active staff |
| `/staff/{id}/confirm` | POST | Moves probation to `active` |
| `/staff/{id}/leave` | POST | Moves active to `left` |
| `/docs`, `/openapi.json` | GET | Served when `DOCS_ENABLED=true`; decoy routes are hidden from OpenAPI |

Invalid input or invalid state transitions return `422`, stale versions return `409`, and internal errors return `500`. `apierr` maps domain error kinds to HTTP status codes and strips invalid input values from error responses.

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
