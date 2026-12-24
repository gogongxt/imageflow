# Security policy

Please report suspected security issues through [GitHub private vulnerability reporting](https://github.com/gogongxt/imgroost/security/advisories/new). Include the release, platform, impact and a minimal reproduction using synthetic data. Do not publish live URLs, images, secrets, database files or recovery material. Only the latest release is maintained. This early release has not undergone an independent security audit.

## Trust boundary

- Single administrator. No public signup, guest uploads, remote fetch, extensions or web installer. A token grants upload access, not access to the library. Public URLs are **not** private capabilities. Only the application should serve the data directory.
- A host administrator can access the database, TOTP seed, media and backups. Protect them with host permissions and encrypted storage. Do not share the volume with another service. Use a local filesystem with working SQLite and file locks. Do not expose the Docker socket.
- Use separate HTTPS origins, restrict the admin origin at the edge, overwrite proxy headers, and limit requests and storage. Only trust the actual proxy peer. The application checks Host, not the physical network path. Never route arbitrary external host names to the admin host.
- TOTP is required. Enrollment and resets happen offline. Recovery codes are single-use. A remembered browser skips the second factor for 24 hours even after ordinary logout. Revoke it under 安全 before leaving a shared device. Rotate API tokens separately. After suspected compromise restore on a clean host, rotate credentials and review the image set before republishing it.
- Treat uploads as untrusted. Original mode preserves the entire file, metadata and animation. Never execute or interpret stored data. A separate image domain is recommended. Conversions decode and re-encode pixels but do not apply EXIF orientation or ICC profiles. Review images for private information before publication.
- Published artifacts use GitHub Actions OIDC. Check signatures and pin the image manifest digest when deploying. Update deliberately after a verified backup.
