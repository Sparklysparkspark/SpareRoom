# SpareRoom

Friend-to-friend encrypted backups for TrueNAS SCALE, over Tailscale.

Each person sets aside space on their NAS (their "spare room") for friends' backups, and backs their own data up to one or more friends. Backups are encrypted on the owner's NAS before they leave, so friends store data they can't read.

> **Status: ready to try, not yet proven on TrueNAS.** Every planned feature works and has been tested against the real Backrest and rest-server, but not yet on a real pair of NASes. Run the checklist in [docs/setup.md](docs/setup.md#before-trusting-it) before relying on it.

## How it works

SpareRoom is a control panel, not a backup engine. The backups run on standard, well-tested tools that keep working even if SpareRoom is stopped or removed:

| Piece | Job |
|---|---|
| [Tailscale](https://tailscale.com) | Private network between friends' NASes. Each person keeps their own tailnet and shares only their SpareRoom machine. |
| [rest-server](https://github.com/restic/rest-server) | Stores friends' encrypted backups. One folder and one login per friend, with a ZFS quota and nightly snapshots. |
| [Backrest](https://github.com/garethgeorge/backrest) ([restic](https://restic.net)) | Encrypts and runs your own backups on a schedule. Restores happen here. |
| **SpareRoom** | Friend invites, space limits, a status dashboard, alerts, test restores, and lost-password recovery. |

More detail: [docs/PLAN.md](docs/PLAN.md).

## Install on TrueNAS (25.10 Goldeye; 24.10 Electric Eel also works)

Follow [docs/setup.md](docs/setup.md). In short:

1. Create a few datasets.
2. Paste [`deploy/truenas/spareroom.yaml`](deploy/truenas/spareroom.yaml) into **Apps > Discover Apps > ⋮ > Install via YAML**, after filling in the placeholders at its top.
3. Create your Backrest login at `http://<nas-ip>:9898`, then sign in to SpareRoom with it at `http://<nas-ip>:30880`.
4. Invite friends or paste their invite codes. Print your recovery kit and give friends recovery pieces.

## What SpareRoom does

- **Invites.** A host makes an invite code for a friend; the friend pastes it. Both approve on their own NAS, and the NASes never need to talk to each other directly, so it works across separate tailnets.
- **Space limits** with a ZFS dataset per friend, plus nightly snapshots so a hacked friend's NAS can't destroy what's stored.
- **Status at a glance**: your backups, friends' backups arriving at your NAS, and plain-language problems.
- **Alerts** to your phone (ntfy) or Discord, from Backrest itself for failures, and from SpareRoom for silence.
- **Test restores**: one click restores a random real file from your latest backup.
- **Lost-password recovery**: a printable recovery kit, and recovery pieces held by friends (any 2 of 3), released only after a 72-hour wait that alerts you.

## Development

Requirements: Node 22.17+, Go 1.25+, Docker (optional).

```sh
# UI with hot reload; API calls go to a Go server on :8080 (set SPAREROOM_API to change)
cd ui && npm install && npm run dev

# Full app: build the UI, then run the Go server that serves it
cd ui && npm run build && cd ..
BACKREST_URL=http://localhost:9898 SPAREROOM_DATA=./tmp \
  SPAREROOM_HTPASSWD=./tmp/.htpasswd SPAREROOM_INCOMING=./tmp/incoming go run .   # http://localhost:8080

# Tests and checks
go test ./...
cd ui && npm run check

# Container image
docker build -t spareroom .
```

Layout:

```
main.go             Go server entry point (embeds ui/build)
internal/app/       HTTP API, sign-in, background checker
internal/backrest/  Backrest API client
internal/codes/     invite and recovery-piece codes
internal/shamir/    password splitting (Shamir's Secret Sharing)
internal/htpasswd/  rest-server's login file
internal/spare/     friends' folder sizes and last backup times
internal/alerts/    ntfy and Discord alerts
internal/store/     SpareRoom's own settings file
internal/web/       serves the UI pages
ui/                 SvelteKit UI
deploy/truenas/     TrueNAS install file
docs/               plan and setup guides
```

Pushing to `main` builds `ghcr.io/sparklysparkspark/spareroom:edge` via GitHub Actions (for testing). Tags like `v0.1.0` publish `:0.1.0`; the install file pins a version so every NAS runs the same one. To release: tag `vX.Y.Z`, then update the version in `deploy/truenas/spareroom.yaml`.

## Credits

Ideas informed by [PeerStash](https://github.com/BPR02/PeerStash), which solves a similar problem. No code is shared.
