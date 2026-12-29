<p align="center"><img src="web/logo.svg" alt="" width="72" height="72"></p>
<h1 align="center">ImageFlow</h1>
<p align="center">A self-hosted image library for one publisher and many readers.</p>
<p align="center">
  <a href="https://gogongxt.github.io/imageflow/">Documentation</a> ·
  <a href="https://github.com/gogongxt/imageflow/releases">Releases</a> ·
  <a href="https://github.com/gogongxt/imageflow/pkgs/container/imageflow">Container</a> ·
  <a href="SECURITY.md">Security</a>
</p>

Paste a screenshot, drop a batch of photos, or import a directory. Copy direct links or Markdown for one image or a whole batch to use in a blog, wiki, or [NoteFlow](https://github.com/gogongxt/noteflow) article. Your images stay on disk as ordinary files. A single Go binary serves the library and keeps an index in SQLite.

![ImageFlow upload workspace](docs/upload.png)

<details>
<summary>Preview the gallery</summary>

![ImageFlow gallery with thumbnails grouped by date](docs/gallery.png)

</details>

- **One administrator.** Create your account in the browser. Optional authenticator codes, single-use recovery codes, and revocable sessions. No registration or anonymous uploads.
- **Stable links.** Keep the original bytes and relative paths on import. Choose the public hostname and path prefix separately from the admin site.
- **Uploads.** Keep originals or convert to JPEG, PNG, or WebP. Save a default format for this browser in **Settings**.
- **Gallery.** Search by filename or direct link, filter by year, month or day, and sort by date or size. Move images to Trash in batches and restore them at the same URLs.
- **English and Simplified Chinese.** Responsive layouts, dark mode, and no third-party scripts or fonts.

**Direct links are public.** Anyone with an image URL can see the file. Originals retain metadata, including GPS coordinates. This is not a private photo vault.

## Quick start

The screenshots show the development build. The 0.3.0 release below predates saved upload preferences and batch selection.

You need Linux (amd64 or arm64) and Docker Compose v2. Use a new directory. The container runs as UID 10001 with a read-only root filesystem.

```sh
mkdir imageflow && cd imageflow
curl -fLO https://github.com/gogongxt/imageflow/releases/download/v0.3.0/compose.yaml
sudo install -d -m 700 -o 10001 -g 10001 data
docker compose up -d --wait
docker compose exec imageflow /imageflow setup-code
```

Open **http://127.0.0.1:61022**, enter the one-time code, then choose a username and password. The code expires after 15 minutes. Running the last command again invalidates the previous code. There is no default account. You can enroll an authenticator now or later under **Settings** (**Security** in 0.3.0).

![First-run setup](docs/setup.png)

On a remote server, forward the port from your computer with `ssh -N -L 61022:127.0.0.1:61022 user@server`. Set your HTTPS origins **before** sharing any links. If GHCR is unavailable, download `imageflow-docker-ARCH.tar.gz` from the same release and load it with `docker load -i FILE` before starting Compose.

## Guides

- [Getting started](https://gogongxt.github.io/imageflow/posts/e80c68c3/) · [HTTPS and reverse proxies](https://gogongxt.github.io/imageflow/posts/86016a77/) · [Nginx example](deploy/nginx.conf)
- [Account security](https://gogongxt.github.io/imageflow/posts/ccf4d1a5/) · [Import without breaking links](https://gogongxt.github.io/imageflow/posts/bafbbe62/) · [Backups and upgrades](https://gogongxt.github.io/imageflow/posts/9454a517/)
- [Release notes](CHANGELOG.md) · [Report a security issue privately](https://github.com/gogongxt/imageflow/security/advisories/new)

## Build from source

Use Linux, Make, and the latest Go 1.26 patch release. The compiled web bundle is checked in. You don't need Node.js to build the server.

```sh
make test
make build                           # dist/amd64/imageflow
make release VERSION=dev             # both architectures and license notices
make image VERSION=dev ARCH=amd64    # requires Docker BuildKit
```

For UI changes, use Node.js 24 and npm:

```sh
npm ci --ignore-scripts
npm run build
make build
npx playwright-core install chromium --only-shell
npm test
```

CI verifies the generated JavaScript, runs Go and browser tests, and exercises the default Compose sandbox. Release tags publish a signed multi-platform image, offline images, standalone binaries, and checksums.

## Build the documentation

The [documentation workflow](.github/workflows/pages.yml) pins [NoteFlow](https://github.com/gogongxt/noteflow), builds the public pages from `docs/`, and reuses the app icon from `web/logo.svg`. To build locally, install NoteFlow v0.10.0, its npm dependencies, and Pandoc 3.13 with `+server`:

```sh
NOTEFLOW_DIR=../noteflow
"$NOTEFLOW_DIR/start.sh" lint --config "$PWD/site.config.docs.mjs"
"$NOTEFLOW_DIR/start.sh" check --config "$PWD/site.config.docs.mjs" --public-only
```

When adding an article, replace `check` with `build` once to generate its stable `abbrlink`. Commit the Markdown, not `dist/docs`.

## License

[AGPL-3.0-or-later](LICENSE). Your images remain yours. Third-party notices are bundled with the binaries and images.
