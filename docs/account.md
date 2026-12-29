---
title: Account security
description: Set up an authenticator, review signed-in devices, and recover access to your library.
date: 2026-12-24
public: true
abbrlink: "ccf4d1a5"
---

ImageFlow has one administrator. If you haven't created the account yet, start with [Getting started](README.md).

![Sign in to ImageFlow](login.png)

## Enroll an authenticator

Choose two-factor authentication during setup, or open **Settings** and find **Account security** after signing in. In version 0.3.0, use the **Security** tab instead. To enable it later, first confirm your password. Scan the QR code or manually enter the secret in your authenticator app (TOTP, SHA-1, six digits, 30 seconds). Enter a current code to finish. ImageFlow generates the QR code locally and discards incomplete enrollment after ten minutes.

Save the eight single-use recovery codes offline, separately from your password. They are shown only once. Never upload a screenshot of the QR code, manual key, or recovery codes.

If your code is rejected, check the time on both the server and your phone. Wait for a new code if you've just used the previous one. ImageFlow will not accept the same time step twice.

## Update your account

- Confirm your current password before changing the username or password. If two-factor authentication is on, also enter a fresh authenticator or recovery code, even on a trusted device. Leave the new password blank to rename only. This does not update the label in your authenticator app.
- To disable two-factor authentication, enter your password and an unused authenticator or recovery code. To move to a new authenticator, disable and re-enable it. Save the new recovery codes; the previous set no longer works.
- Changing credentials or two-factor settings replaces the current session and revokes every other session and trusted device.

## Replace recovery codes

The **Two-factor authentication** row shows how many codes are left, not the codes themselves. If you are running low or lose your copy, choose **Replace codes**. Confirm your password and an unused authenticator or recovery code. Save the new set of eight codes immediately. All previous codes stop working, other sessions and trusted devices are revoked, and your existing authenticator stays connected.

## Review devices

A session lasts 12 hours. Trusting a browser lets it skip the second factor for 24 hours, but the password is still required. Signing out ends the current session, **not** the trust period, unless you select **Forget this browser**. Never trust a shared device. Use **Sessions & devices** to revoke individual sessions and devices or sign out everywhere.

## Recover access

If you lose your phone, use a recovery code in the authenticator field. If you've also lost the codes or forgotten your password, you need access to the host. [Back up the data](backup.md), then run:

```sh
docker compose stop
docker compose run --rm imageflow reset-admin --confirm --user admin
docker compose up -d --wait
```

Replace `admin` with your preferred username. This offline reset replaces the credentials, enrolls a new authenticator, and revokes sessions, trusted devices, and old recovery codes. Save the new secret and recovery codes printed in your terminal. Your images stay in place. The first-run `setup-code` command cannot reset an existing account.
