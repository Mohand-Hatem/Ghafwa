# ADR 0003: Short-lived JWT access token and a stored refresh token in a cookie

Status: accepted

## Context

Ghafwa needs sign in for customers, assistants and admins. It is one application with one database. A website will be built on top of the API later. Accounts hold addresses and orders, and admins control prices and stock, so a stolen session matters, and it must be possible to end sessions.

## Decision

- **Access token:** a JWT signed with HS256, valid for 30 minutes, holding the user id and role. It is returned in the response body and sent back in `Authorization: Bearer`. The website keeps it in memory.
- **Refresh token:** 32 random bytes, valid for 7 days, sent only in an `HttpOnly`, `Secure`, `SameSite=Strict` cookie limited to `/api/v1/auth`. The database stores its SHA-256.
- **Rotation:** each refresh token works once. Sending a spent one again ends every session of that user, because two parties hold it.
- **Passwords:** bcrypt.

## Alternatives considered

| Option | Why not |
|---|---|
| Server-side session id only | The simplest choice, with immediate revocation and one lookup per request. It fits a single application well. It was passed over in favour of the JWT and refresh pattern, which is what most public APIs use and which keeps ordinary requests free of a session lookup. |
| JWT only, with a long lifetime | Cannot be revoked: a stolen token works until it expires. |
| Both tokens in the response body | A script injected into the website could read and take the 7-day token. |
| Both tokens in cookies | The browser would send the access token by itself, so every endpoint that changes data would need CSRF protection, to protect a token that lives 30 minutes. |

## Consequences

- Blocking a user or changing a role takes effect within 30 minutes, not at once. A route that cannot accept that must read the user from the database.
- The website must call refresh when it loads, and only one refresh at a time: two concurrent calls with the same token count as reuse and end all sessions.
- The website and the API must be on the same site (for example `ghafwa.com` and `api.ghafwa.com`), or `SameSite=Strict` blocks the cookie and CSRF protection has to be designed.
- A future mobile app has to handle the cookie, or the API has to offer it another way to carry the refresh token.
- Injected script can still send requests as the user while the page is open. The design limits theft of tokens, not misuse during an active injection.
- Changing `JWT_SECRET` invalidates all access tokens. Refresh tokens keep working, so clients recover by refreshing.
