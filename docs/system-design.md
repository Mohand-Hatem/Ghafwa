# System design

How Ghafwa works as a running system. Solid lines exist today; dashed lines are planned. Code rules are in [architecture.md](architecture.md), tables in [database.md](database.md).

## 1. The system

```mermaid
flowchart LR
    client["Client<br/>Postman, Swagger UI"]
    web["Website"]
    operator["Operator"]

    subgraph app["Ghafwa API: one Go process"]
        api["Gin HTTP server"]
        cli["cmd/createadmin"]
    end

    pg[("PostgreSQL<br/>all data of record")]
    redis[("Redis<br/>rate limit counters")]
    cloud["Cloudinary<br/>product images"]
    pay["Payment gateway"]

    client -->|HTTP and JSON| api
    web -.->|HTTPS| api
    operator -->|terminal| cli
    api -->|SQL| pg
    cli -->|SQL| pg
    api -->|count attempts| redis
    api -->|upload and delete images| cloud
    api -.-> pay

    classDef planned stroke-dasharray: 5 5
    class web,pay planned
```

- PostgreSQL is required. The server does not start without it.
- Redis is optional. Without it sign in still works, with no rate limit.
- Cloudinary is optional. Without it everything works except image upload.

## 2. Inside the application

```mermaid
flowchart TB
    req["HTTP request"] --> mw["Middleware: RequestID, AccessLog, Recovery"]
    mw --> router["Router (internal/app)"]

    router --> health["/health"]
    router --> catalog
    router --> users

    subgraph catalog["catalog module"]
        ch["public handlers"] --> cs["store"]
        ah["admin handler"] --> as["service"] --> cs
    end

    subgraph users["users module"]
        uh["handler"] --> us["service"] --> ust["store"]
    end

    cs --> pg[("PostgreSQL")]
    ust --> pg
    health -->|ping| pg
    as --> cloud["Cloudinary"]
    uh --> rl["platform/ratelimit"] --> redis[("Redis")]
```

A module has a `service` only when it has business rules ([ADR 0002](adr/0002-service-layer-when-needed.md)). In the catalog, public reads go from the handler to the store, and changes go through the service.

## 3. Sign in

```mermaid
sequenceDiagram
    actor C as Client
    participant H as users handler
    participant R as Redis
    participant S as service
    participant D as PostgreSQL

    C->>H: POST /auth/login (email, password)
    H->>R: count this IP, then this IP and email
    alt over the limit
        H-->>C: 429 with Retry-After
    else allowed, or Redis is down
        H->>S: login
        S->>D: find user by email
        S->>S: compare with bcrypt
        alt wrong or blocked
            H-->>C: 401
        else correct
            H->>S: start a session
            S->>D: save the refresh token hash
            H-->>C: 200, access token in the body, refresh token in a cookie
        end
    end
```

## 4. A protected request

```mermaid
sequenceDiagram
    actor C as Client
    participant A as RequireAuth
    participant R as RequireRole
    participant H as handler

    C->>A: request with Authorization: Bearer token
    alt missing, forged or expired
        A-->>C: 401
    else valid
        A->>R: user id and role from the token
        alt role not allowed
            R-->>C: 403
        else allowed
            R->>H: continue
            H-->>C: response
        end
    end
```

No database query is needed to check the token. `RequireRole` guards `/api/v1/admin`: most of it for admins, and listing products and changing price and stock for assistants too.

## 5. Renewing the access token

```mermaid
flowchart TB
    start["POST /auth/refresh with the cookie"] --> known{"token known?"}
    known -->|no| deny["401"]
    known -->|yes| spent{"already used?"}
    spent -->|yes| all["end every session of the user"] --> deny
    spent -->|no| valid{"not expired and account active?"}
    valid -->|no| deny
    valid -->|yes| rotate["one transaction: revoke old, save new"] --> ok["200, new access token and cookie"]
```

The reasoning is in [ADR 0003](adr/0003-jwt-access-token-and-refresh-cookie.md).

## 6. Uploading an image

```mermaid
flowchart TB
    start["POST /admin/products/{id}/images"] --> check{"5 MB or less, JPEG, PNG or WebP, both alt texts?"}
    check -->|no| bad["400"]
    check -->|yes| target{"product and variant exist?"}
    target -->|no| missing["error"]
    target -->|yes| up["upload to Cloudinary"] --> save{"saved in PostgreSQL?"}
    save -->|yes| ok["201"]
    save -->|no| undo["delete the uploaded file"] --> fail["error"]
```

## Not designed yet

Cart, orders, stock reservation, payments and their webhooks, background jobs (outbox), caching, and deployment. The intended approach is in section 7 of [requirements.md](requirements.md).
