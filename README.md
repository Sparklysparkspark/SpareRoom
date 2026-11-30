# SpareRoom

Friend-to-friend encrypted backups for TrueNAS SCALE, over Tailscale.

Each person sets aside space on their NAS for friends' backups. Backups are encrypted on the owner's NAS before they leave, so friends store data they can't read.

SpareRoom is a setup assistant and dashboard. The backups themselves run on standard tools (Tailscale, restic via Backrest, and a storage server), so they keep working even if SpareRoom is stopped.

Status: planning. See [docs/PLAN.md](docs/PLAN.md).
