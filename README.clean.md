# 3x-ui Clean

Unofficial GPL-3.0 fork of [MHSanaei/3x-ui](https://github.com/MHSanaei/3x-ui). Original authorship and license are retained.

## Changes

- Commercial sponsor slots, sponsor navigation and remote sponsor data/logo requests are disabled.
- The existing sponsor API returns an empty list for compatibility.
- Linux installation, CLI updates and panel release checks use this fork's releases.
- Existing Xray configuration, database paths and service names remain unchanged.

## Release status

Do not install until a tested stable release exists at https://github.com/Etherealie/3x-ui-clean/releases. The source branch itself is not an installation package.

Maintainer: enable Actions for this fork, merge reviewed changes to main, then run the **Release 3X-UI** workflow on main with **publish_stable** checked. It builds the upstream Linux/Windows architecture matrix, runs focused Clean tests and verifies release asset checksums before publishing a stable release. Do not publish a second release with the same embedded version.

## Linux installation (after a stable release is published)

```bash
curl -fL https://raw.githubusercontent.com/Etherealie/3x-ui-clean/main/install.sh -o /tmp/3x-ui-clean-install.sh
bash /tmp/3x-ui-clean-install.sh
```

Inspect the script before running it as root. No stable package has been verified during initial development.

## Migrating an existing installation

Do not uninstall upstream first. Confirm the installed version and database type, take a VPS snapshot and back up the database, certificates, configuration, service environment and existing binaries. For SQLite, stop the service before copying the database (including any WAL/SHM files); for PostgreSQL, use a consistent database backup. Keep the snapshot until you have tested panel login, subscriptions, inbounds, outbound rules and WARP.

The installation paths are intentionally unchanged, but migrations and rollback have not been validated on a running VPS. Automatic rollback is not implemented. A staging VPS is strongly recommended before replacing production.
