---
title: Getting started with ImageFlow
description: Start a container, create your account, and publish your first image.
date: 2026-12-24
public: true
abbrlink: "e80c68c3"
---

ImageFlow hosts images for your blog, notes, or website. One account manages the library; readers don't need accounts. **Anyone with a direct link can view the image.** Keep private photos and sensitive screenshots out of this library.

![Upload a batch or paste a screenshot](upload.png)

This guide shows the development build. In the 0.3.0 release below, account controls are under **Security** instead of **Settings**, and saved format preferences and batch selection are not yet available.

## Start the server

Use Docker Compose v2 on Linux amd64 or arm64. Start in a new directory and keep the data on a local disk. ImageFlow runs as an unprivileged user, so the data directory must be writable by UID 10001.

```sh
mkdir imageflow && cd imageflow
curl -fLO https://github.com/gogongxt/imageflow/releases/download/v0.3.0/compose.yaml
sudo install -d -m 700 -o 10001 -g 10001 data
docker compose up -d --wait
docker compose exec imageflow /imageflow setup-code
```

The last command prints a one-time setup code in your terminal. It does not set a default password. The code expires in 15 minutes. Run the command again to replace it. Do not paste the code into a URL, issue, or chat.

## Create your account

Open `http://127.0.0.1:61022`. Use that exact address: the server checks the hostname and port. To try a remote installation, open a tunnel from your computer first:

```sh
ssh -N -L 61022:127.0.0.1:61022 user@server
```

![Create the administrator account](setup.png)

1. Paste the setup code. Choose a username and a strong, unique password.
2. Scan the QR code with an authenticator, or skip this step and enable it later under **Settings** in [Account security](account.md). We recommend two-factor authentication on public deployments.
3. If you enabled two-factor authentication, store the eight recovery codes offline. Each works only once.

You're now signed in. Registration closes as soon as the account exists. Before sharing links, [configure HTTPS and a public image origin](operations.md). Otherwise the URLs you copy will point to your own loopback address.

## Publish an image

Choose a format, then drag files onto the page or paste a screenshot. Copy the URL or Markdown from the completed upload. Test the URL in a signed-out browser. To publish a collection that already has links, [import the original directory](import.md) instead of uploading each file again.

If you usually upload WebP, choose **WebP** under **Settings → Default upload format**. The choice applies immediately and is saved in this browser. Selecting a different format on **Upload** won't change your saved default. Use the translation icon in the header to switch between English and Simplified Chinese.

Open a thumbnail to review the successful uploads using the arrow keys. When the queue finishes with at least two successful uploads, choose **Copy all** and then **Direct links** or **Markdown**. This copies one entry per line in the order shown, skipping failures. **Clear finished** removes finished rows from this tab, not images from the server.

For temporary failures, **Try again** uses the format and quality you originally chose. If the connection dropped, check **Gallery** first: the server may already have saved the image.

## Find an image

![Gallery filtered to October, with two images selected and a calendar showing counts by year and month](gallery.png)

Search **Gallery** or **Trash** by the original filename, part of a stored path, or a direct link. Pasting a full URL looks up the exact path in your library, even if the hostname has changed. ImageFlow never fetches the URL.

Choose a year or month in the sidebar, or select a highlighted day on the calendar. On a small screen, open **Dates** first. The arrows skip months without matches. Counts include all pages of the current search, using your browser’s time zone. Choose **All dates** to remove only the date filter.

Open **Filters** to enter a month directly or sort by date or file size. Search terms stay out of the address bar, and each view keeps its own filters until you reload.

Open a thumbnail and use the arrow keys to step through the current page. Press **Esc** or click the empty space around the image to close the preview.

## Manage multiple images

Choose **Select**, then click thumbnails or use **Select page**. Selection is limited to the current page (up to 60 images). Changing pages, filters, search terms or sort order clears it.

In **Gallery**, choose **Move to trash** to stop serving the selected images. In **Trash**, choose **Restore** to make the same links work again, or **Delete permanently** to remove the files. Confirm the selection before proceeding. If some changes fail, the affected images still on the page stay selected.

Permanent deletion cannot be undone. Removing an image from the server cannot recall copies saved by readers or third-party caches.

## Formats and limits

- Input: JPEG, PNG, WebP, GIF, and BMP. Choose original, JPEG, PNG, or WebP output. Animated GIF and WebP require original mode. SVG and APNG are not supported.
- Each input and output must fit within 16 MiB, 12,000 pixels per side, and 16 megapixels. Animations are limited to 256 frames and 64 megapixels across all frame canvases.
- Original mode preserves the full file, including location metadata. Conversion strips metadata but does not apply EXIF orientation or ICC profiles. JPEG and WebP accept quality values from 1 to 100 (default 85).

## Offline installation

Download `compose.yaml` and the matching `imageflow-docker-ARCH.tar.gz` from [Releases](https://github.com/gogongxt/imageflow/releases). [Verify the files](backup.md) and load the image before running Compose:

```sh
docker load -i imageflow-docker-amd64.tar.gz
```

Use `arm64` instead on ARM servers. Files named `imageflow-linux-ARCH.tar.gz` contain a standalone executable, not a container image.
