# Changelog

## Unreleased

- Copy direct links or Markdown for completed uploads in display order. Retry temporary failures manually with the original conversion settings.
- Search Gallery and Trash by filename, stored path or direct link. Combine a month filter with sorting by date or size.
- Simplify the light and dark interfaces, show uploads only when needed, and defer the trust option until sign-in actually requires a second factor.
- Require an unused second factor for account edits when 2FA is enabled. Check the remaining recovery code count, replace codes without re-enrolling, or forget a trusted browser at sign-out.

## 0.2.0 · ImageFlow

- New product name, responsive web interface, dark mode, and public documentation built with NoteFlow.
- Browser onboarding protected by a short-lived, single-use setup code issued on the server. No default credentials or public signup.
- Optional two-factor authentication with local QR generation, verification before activation and one-time recovery codes. Changing credentials or second-factor settings revokes all other sessions and trusted devices.
- Only the signed-in administrator can upload. Removed standalone upload credentials and third-party upload endpoints.
- Import a directory with `imageflow import --source DIR`. Original paths and bytes are retained, including supported BMP files. Set `IMAGEFLOW_IMAGE_PATH` to `/i/`, `/` or a custom prefix.
- **Upgrade:** use the new Compose file, `IMAGEFLOW_` configuration, `imageflow` service and `imageflow.db`. Restore a stopped backup to a separate directory first. Schema v2 retires old upload credentials and sessions. See [backup and upgrade](docs/backup.md).

## 0.1.0

Initial single-admin image server with SQLite storage, standalone CLI, thumbnails, date-based browsing, recycle bin, offline backups, integrity checks and multi-architecture Linux releases.
