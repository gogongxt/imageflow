---
title: Import without breaking links
description: Copy an image directory, preserve filenames and paths, and check existing links before switching traffic.
date: 2026-12-24
public: true
abbrlink: "bafbbe62"
---

Import an image directory, not an application backup. ImageFlow copies supported files without renaming or re-encoding them. It doesn't read account details or settings from the source. [Create your account](README.md) first and keep the new data directory separate from the source.

## Match the URL to the directory

Suppose the original file is `/srv/photos/2022/12/31/a.jpg`. Mount `/srv/photos` as the source and set `IMAGEFLOW_PUBLIC_URL=https://img.example.org`. Choose the prefix in your [deployment settings](operations.md) to match the part of the URL before `2022`:

| Existing URL path | `IMAGEFLOW_IMAGE_PATH` |
| --- | --- |
| `/i/2022/12/31/a.jpg` | `/i/` (default) |
| `/2022/12/31/a.jpg` | `/` |
| `/photos/2022/12/31/a.jpg` | `/photos/` |

Keep the original scheme, hostname, and port. Don't include the same prefix in the mount and the URL setting, or you may end up with `/i/i/…`. The `/i/` route remains readable as an alias. Admin routes and `/api/` are reserved. Paths nested under `/i/` cannot be used as custom prefixes. For several historical domains or path conventions, preserve any additional aliases at your reverse proxy.

## Preview the import

Use a read-only snapshot containing only images you intend to publish. UID 10001 must be able to traverse the directories and read the files. Adjust permissions on the snapshot rather than the live source. Keep the source and destination outside each other. Allow room for a complete copy, thumbnails, the index, and a backup.

```sh
docker compose stop
docker compose run --rm -T -v /srv/photos:/source:ro imageflow \
  import --source /source --dry-run
```

Review `new`, `skipped`, and `failed`. The importer skips hidden entries, symlinks, unsupported extensions, and directories named `cache`, `recycle`, or ending in `_auto_delete`. Files must match their extensions and meet the [format and size limits](README.md). A skipped image will not have a working link on the new server.

## Copy and verify

```sh
docker compose run --rm -T -v /srv/photos:/source:ro imageflow \
  import --source /source
docker compose run --rm -T imageflow doctor
docker compose up -d --wait
```

The gallery uses the last three parent directories as `YYYY/MM/DD` when possible, otherwise the file modification time. Repeating an import skips identical files. Name conflicts and decode failures return a nonzero exit status without overwriting files. Successful imports are retained. Importing again **does not sync deletions**.

## Switch traffic

Freeze writes on the old service before the final copy. Check additions and removals against the snapshot so you don't republish a withdrawn image. Compare file checksums and test a sample of links from real articles, including spaces, non-ASCII filenames, mixed case, and animations. Verify that trashed images are not accessible. Keep a [rollback copy](backup.md) before pointing the original image hostname at ImageFlow.
