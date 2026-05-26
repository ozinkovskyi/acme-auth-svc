# Session lifecycle

## Refresh-token rotation

Every refresh issues a NEW refresh token and invalidates the old one. This is the standard defense against token theft.

```
T0:  POST /oauth/token grant_type=authorization_code
     → access_1, refresh_1

T+10m:  access_1 expires
T+10m:  POST /oauth/token grant_type=refresh_token refresh_token=refresh_1
        → access_2, refresh_2
        (refresh_1 is now invalid; using it again returns 401)
```

## Detecting token theft

If we receive a `refresh_token=X` and X has already been used (rotated), we know one of two things happened:
1. Network retry — the client thinks the previous refresh failed and is trying again.
2. Token theft — an attacker stole the refresh token from a victim's storage.

We can't tell these apart, so we treat the worse case and **revoke the entire session** (including the rotated successor token). The user has to log in again. The legitimate client will see this and prompt for re-auth.

## Session revocation

Three triggers:
1. **Explicit logout** — client calls `POST /sessions/{id}/revoke`. Returns 204.
2. **Detected reuse** — see above.
3. **Admin revocation** — internal tool calls the same endpoint.

After revocation, all refresh attempts return 401 with `error=invalid_grant`. Existing access tokens continue to work until they expire (≤15 min) — this is acceptable because:
- Access tokens are short-lived by design.
- Real-time revocation requires a per-request lookup, which we explicitly avoid.

## Session storage

Sessions live in Redis (key `session:<id>`, TTL = refresh-token TTL). On rotation we update the stored refresh-token hash atomically (Lua script) to prevent races.

## Concurrent sessions per user

We allow N sessions per user (different devices, different browsers). Each session has its own refresh-token chain. Revoking one does not affect others.
