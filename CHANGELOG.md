# Changelog

## 0.1.0

First public testing release. Single-admin Go server with mandatory TOTP, standalone SQLite storage, upload-only tokens, JPEG / PNG / GIF / WebP, thumbnails, date-based browsing, recycle bin, offline backups, integrity checks and an EasyImages import CLI. Linux amd64 and arm64. No automatic upgrade or online migration.

Known limits: no APNG, BMP or SVG; 16 MiB and 16 megapixels per image. No automatic EXIF rotation. No automatic replication, off-site backup, or recovery of old PHP settings. File operations and SQLite are separate durability domains: verify with `doctor` after an unclean stop. Test migrations on a copy before changing DNS or proxy routing.
