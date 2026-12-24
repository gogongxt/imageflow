---
title: Backups and upgrades
description: Back up the database and originals, test a restore, and verify signed releases before upgrading.
date: 2026-12-24
public: true
abbrlink: "9454a517"
---

`data/imageflow.db` holds the account and image index. `images/` and `trash/` contain the originals. `thumbs/` can be rebuilt. Maintenance commands require exclusive access to the data directory. Run these examples next to `compose.yaml`.

## Create a backup

The archive contains authenticator secrets and session data. Encrypt backups and store a copy off-site. Save the Compose file and `.env` separately.

```sh
umask 077
docker compose stop
docker compose run --rm -T imageflow doctor && \
  docker compose run --rm -T imageflow backup > "imageflow-$(date +%Y%m%d-%H%M%S).tar.gz"
docker compose up -d --wait
```

Use `-T` to preserve the binary stream. Check the exit status of `doctor` and `backup`, then test the archive in a separate directory. The presence of a file alone doesn't mean the backup succeeded. `doctor` checks SQLite integrity and the SHA-256 digest of each indexed original. Run it after an unclean shutdown: filesystem changes and database transactions do not commit as a single unit.

## Test a restore

Start in a new directory with the matching Compose file and settings. Only extract trusted backups. Never overwrite your sole working copy. Restoring an older database can restore previously revoked sessions, so reset the account before exposing the service.

```sh
mkdir -m 700 data
tar -xzf /protected/backup.tar.gz --no-same-owner -C data
sudo chown -R 10001:10001 data
docker compose run --rm imageflow doctor
docker compose run --rm imageflow reindex --dry-run
docker compose run --rm imageflow reindex
docker compose run --rm imageflow reset-admin --confirm
docker compose up -d --wait
```

Review the dry run first. `reindex` rebuilds thumbnails and publishes supported, unindexed files under `images/`. An [account reset](account.md) enrolls a new authenticator. Test the restored service on a separate port or hostname before switching traffic.

## Upgrade

Read the [changelog](https://github.com/gogongxt/imageflow/blob/main/CHANGELOG.md), verify the backup, update the [image reference](operations.md), then run `docker compose pull && docker compose up -d --wait`. To roll back, restore both the previous image and the matching data snapshot.

**Upgrading from 0.1:** restore a stopped backup to a new directory. Rename its single `.db` file to `imageflow.db` before starting any command. Use the new Compose file and `IMAGEFLOW_` settings. Opening the database upgrades the schema and clears prior sessions and upload credentials. The existing password and authenticator still work. For images alone, use a [directory import](import.md) instead.

## Verify a release

Download `SHA256SUMS`, `SHA256SUMS.sigstore.json`, and the required assets from [Releases](https://github.com/gogongxt/imageflow/releases). Use Cosign to check the workflow identity before checking the files:

```sh
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/gogongxt/imageflow/.github/workflows/ci.yml@refs/tags/v0.2.0 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
```

Substitute the matching tag for other releases. For container images, use `cosign verify` with the same identity and issuer and the manifest digest from the release page.
