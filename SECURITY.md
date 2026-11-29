# Security policy

## Reporting a vulnerability

Please report vulnerabilities privately using [GitHub security advisories](https://github.com/projector22/symmetrical-spoon/security/advisories/new) rather than opening a public issue. You should receive a response within a week.

## Supported versions

Only the latest release receives security fixes.

## Design notes

- Passwords are hashed with bcrypt. Session tokens are 128-bit random values stored only as SHA-256 hashes.
- Session cookies are `HttpOnly` and `SameSite=Lax`. Set `COOKIE_SECURE=true` when serving over HTTPS.
- Sign-in and sign-up are rate limited per IP address.
- The secret code never leaves the server until a game is finished.
- The container runs as a non-root user on a distroless base image.
