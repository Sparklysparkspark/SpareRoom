# SpareRoom

Friend-to-friend encrypted backups for TrueNAS SCALE, over Tailscale.

Each person sets aside space on their NAS (their "spare room") for friends' backups, and backs their own data up to one or more friends. Backups are encrypted on the owner's NAS before they leave, so friends store data they can't read.

> **Status: early.** The backup tools are ready to try between two NASes (Phase 0). The SpareRoom control panel is a **preview with sample data**: it shows how the app will look but doesn't manage anything yet.

## How it works

SpareRoom is a control panel, not a backup engine. The backups run on standard, well-tested tools that keep working even if SpareRoom is stopped or removed:

| Piece | Job |
|---|---|
| [Tailscale](https://tailscale.com) | Private network between friends' NASes. Each person keeps their own tailnet and shares only their SpareRoom machine. |
| [rest-server](https://github.com/restic/rest-server) | Stores friends' encrypted backups. One folder and one login per friend, with a ZFS quota and nightly snapshots. |
| [Backrest](https://github.com/garethgeorge/backrest) ([restic](https://restic.net)) | Encrypts and runs your own backups on a schedule. Restores happen here. |
| **SpareRoom** | Setup wizard, friend invites, space limits, a group dashboard, alerts, and recovery help. *(Preview only today.)* |

More detail: [docs/PLAN.md](docs/PLAN.md).

## Install on TrueNAS (24.10 Electric Eel or newer)

1. Follow [docs/phase0.md](docs/phase0.md). It walks through datasets, the Tailscale key, and sharing with a friend.
2. The install file is [`deploy/truenas/spareroom.yaml`](deploy/truenas/spareroom.yaml). Paste it into **Apps > Discover Apps > ⋮ > Install via YAML** after filling in the placeholders listed at its top.
3. Ports on your NAS:
   - `9898`: Backrest (your backups and restores)
   - `30880`: SpareRoom control panel preview

**Save your backup password in a password manager when you set it.** Until the recovery features exist, a lost password means that backup can't be opened.

## Development

Requirements: Node 22.17+, Go 1.25+, Docker (optional).

```sh
# UI with hot reload (sample data)
cd ui && npm install && npm run dev

# Full app: build the UI, then run the Go server that serves it
cd ui && npm run build && cd ..
go run .                      # http://localhost:8080

# Tests and checks
go test ./...
cd ui && npm run check

# Container image
docker build -t spareroom .
```

Layout:

```
main.go             Go server entry point (embeds ui/build)
internal/web/       serves the UI pages
ui/                 SvelteKit UI (src/lib/mock.ts holds the sample data)
deploy/truenas/     TrueNAS install file
docs/               plan and setup guides
```

Pushing to `main` builds `ghcr.io/sparklysparkspark/spareroom:edge` via GitHub Actions. Tags like `v0.1.0` publish matching version tags.

## Credits

Ideas informed by [PeerStash](https://github.com/BPR02/PeerStash), which solves a similar problem. No code is shared.
