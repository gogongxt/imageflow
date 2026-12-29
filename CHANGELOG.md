# Changelog

## 0.3.1 · ImageFlow

- Select images on the current page to move them to Trash, restore them, or permanently delete them from Trash.
- Keep the gallery width stable when switching dates. Click outside a preview or in the blank margins around the image to close it.
- Choose a default upload format for this browser in **Settings**, alongside account security and device controls.
- Switch between English and Simplified Chinese from the translation menu. Highlight **Clear finished** on hover and keyboard focus.
- **Upgrade from 0.3.0:** [Back up your data](docs/backup.md), set `IMAGEFLOW_IMAGE=ghcr.io/gogongxt/imageflow:0.3.1` in `.env`, then run `docker compose pull && docker compose up -d --wait`. No database migration is required. Existing `#security` bookmarks open **Settings**.

## 0.3.0 · ImageFlow

- Browse Gallery and Trash by year, month or day. The desktop sidebar and mobile date picker count matches across all pages in your browser’s time zone.
- Search by filename, stored path or direct link. Sort by date or file size without losing your search or date selection.
- Copy direct links or Markdown for completed uploads in display order. Retry temporary failures with the original conversion settings.
- Refresh the app icon, light and dark themes, mobile navigation and account settings. Show the upload queue only when needed and the trust option only when sign-in requires a second factor.
- Require a fresh authenticator or recovery code for account edits when two-factor authentication is enabled. Check the remaining recovery code count, replace codes without re-enrolling, or forget a trusted browser at sign-out.
- **Upgrade from 0.2.0:** [Back up your data](docs/backup.md), set `IMAGEFLOW_IMAGE=ghcr.io/gogongxt/imageflow:0.3.0` in `.env`, then run `docker compose pull && docker compose up -d --wait`. No database migration is required.

## 0.2.0 · ImageFlow

- New product name, responsive web interface, dark mode, and public documentation built with NoteFlow.
- Browser onboarding protected by a short-lived, single-use setup code issued on the server. No default credentials or public signup.
- Optional two-factor authentication with local QR generation, verification before activation and one-time recovery codes. Changing credentials or second-factor settings revokes all other sessions and trusted devices.
- Only the signed-in administrator can upload. Removed standalone upload credentials and third-party upload endpoints.
- Import a directory with `imageflow import --source DIR`. Original paths and bytes are retained, including supported BMP files. Set `IMAGEFLOW_IMAGE_PATH` to `/i/`, `/` or a custom prefix.
- **Upgrade:** use the new Compose file, `IMAGEFLOW_` configuration, `imageflow` service and `imageflow.db`. Restore a stopped backup to a separate directory first. Schema v2 retires old upload credentials and sessions. See [backup and upgrade](docs/backup.md).

## 0.1.0

Initial single-admin image server with SQLite storage, standalone CLI, thumbnails, date-based browsing, recycle bin, offline backups, integrity checks and multi-architecture Linux releases.
