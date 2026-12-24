---
title: HTTPS and reverse proxies
description: Choose separate admin and image origins, preserve the Host header, and configure storage limits.
date: 2026-12-24
public: true
abbrlink: "86016a77"
---

The [default Compose file](README.md) publishes a port on the host's loopback interface only. Use a reverse proxy for HTTPS. For public deployments, give the admin site its own hostname and restrict access to a VPN or known clients. The image hostname can remain public.

## Configure the origins

Create `.env` next to `compose.yaml`. For example, to publish images at `https://img.example.org/i/…` and manage them at `https://manage.example.org`:

```dotenv
IMAGEFLOW_ADMIN_URL=https://manage.example.org
IMAGEFLOW_PUBLIC_URL=https://img.example.org
IMAGEFLOW_IMAGE_PATH=/i/
IMAGEFLOW_HOST_PORT=61022
IMAGEFLOW_QUOTA_BYTES=10737418240
TZ=Asia/Shanghai
```

For a single hostname, leave `IMAGEFLOW_PUBLIC_URL` empty. Use origins with a scheme, hostname, and optional port, but no path. Non-loopback origins require HTTPS. The hostname and port you visit must match the configured admin origin. See [preserving existing links](import.md) for path prefixes.

Apply the changes with `docker compose up -d --wait`. Adapt the hostnames, upstream port, and certificate paths in the [Nginx example](https://github.com/gogongxt/imageflow/blob/main/deploy/nginx.conf). Both hosts can forward to `127.0.0.1:61022`. **Preserve the original Host header.** Never rewrite the image hostname to the admin hostname or expose `data/` through a static file server.

## Trust the right proxy

The outermost trusted proxy must overwrite `X-Real-IP`. Do not forward a client-supplied value. By default, ImageFlow uses the TCP peer for rate limiting. Set `IMAGEFLOW_TRUSTED_PROXIES` only after verifying the actual peer address. Use a comma-separated list of IP addresses or narrow CIDRs. Do not guess the Docker gateway. Behind a CDN, restrict requests to trusted upstreams and configure client IP handling at the edge.

Login, setup, and sensitive account changes share an in-memory allowance of 15 attempts per IP and 120 globally per five-minute window. Restarting clears the counters. Clients behind a proxy may share a limit. Set request size, connection, and rate limits at the edge too. Disable logging of request bodies and credentials. Enable [two-factor authentication](account.md).

## Storage and runtime settings

- `IMAGEFLOW_QUOTA_BYTES` limits new uploads by the total size of indexed originals, including trash. `0` means unlimited. Imports bypass the quota. Monitor free disk space separately for thumbnails, SQLite, and backups.
- Use local storage with working SQLite locks. Run only one instance per directory. The container runs as UID 10001 with a 768 MiB memory limit and processes one upload at a time. Schedule [backups](backup.md).
- Pin `IMAGEFLOW_IMAGE` to `ghcr.io/gogongxt/imageflow@sha256:…` using the manifest digest on the release page. The standalone binary also accepts `IMAGEFLOW_DATA_DIR`, `IMAGEFLOW_PORT`, and `IMAGEFLOW_BIND`, defaulting to `./data`, `8080`, and `127.0.0.1`.
- `GET /healthz` checks database connectivity, not the integrity of every file. Use `docker compose ps` and `docker compose logs --tail 100` for status and logs. A 404 on the login page usually means the browser or proxy used the wrong host or port.
