# Security policy

Please report suspected security issues through [GitHub private vulnerability reporting](https://github.com/gogongxt/imageflow/security/advisories/new). Include the release, platform, impact and a minimal reproduction using synthetic data. Do not publish live URLs, images, secrets, database files or recovery material. Only the latest release is maintained. This early release has not undergone an independent security audit.

## Trust boundary

- Single administrator. No public signup, guest uploads, remote fetch or third-party upload credentials. An empty instance requires a 15-minute code from `imageflow setup-code` on the host. Never share it. Reissuing invalidates the previous code. Registration closes once the first account is created.
- The host administrator can access the database, TOTP seed, media and backups. Protect them with host permissions and encrypted storage. Do not share the volume with another service. Use a local filesystem with working SQLite and file locks. Do not expose the Docker socket.
- Use separate HTTPS origins, restrict the admin origin at the edge, overwrite proxy headers, and limit requests and storage. Only trust the actual proxy peer. The application checks Host, not the physical network path. Never rewrite arbitrary external host names to the admin host.
- Enable TOTP for public deployments. Recovery codes are single-use. A remembered browser skips the second factor for 24 hours even after ordinary logout. Choose **Forget this browser** when signing out or revoke it under **Sessions & devices** before leaving a shared device. With TOTP enabled, changing credentials or replacing recovery codes still requires a password and an unused second factor. After suspected compromise restore on a clean host, rotate credentials and review images before republishing.
- Public URLs are not private capabilities. Treat uploads as untrusted. Original mode preserves the entire file, metadata and animation. Never execute or interpret stored data. Only the application should serve files from the data directory. Conversions decode and re-encode pixels but do not apply EXIF orientation or ICC profiles. Check for private information before publication.
- Published artifacts use GitHub Actions OIDC. Verify signatures and pin the image manifest digest. Update deliberately after a verified backup.
