# SpareRoom plan

Buddy backup network for a small group of friends with TrueNAS SCALE boxes. Each person sets aside space ("a spare room") on their NAS for friends' encrypted backups, and backs their own data up to one or more friends.

## Core rule: SpareRoom is a control plane only

The SpareRoom app sets things up, watches them, and explains status in plain language. It is never in the path of a backup or a restore.

- **Data plane** (standard tools, keep running if SpareRoom is stopped or deleted):
  - Tailscale: private network between the NASes
  - Storage server for friends' backups: rest-server with a ZFS dataset per friend (leading) or SFTPGo. Decided in Phase 0.
  - Backrest (restic): schedules, encrypts, and runs this NAS's own backups
- **Control plane** (SpareRoom, separate container): setup wizard, invites and pairing, space allocation, group dashboard, alerts, test restores, recovery helper.

Acceptance test for every feature: stop the SpareRoom container. Backups must still run on schedule, and restores must still work through Backrest's own UI.

### Guardrails for the SpareRoom container
- Writes only the standard config of the data-plane tools (Backrest API, storage server users/quotas). No SpareRoom-specific formats in the data path.
- No Docker socket, no TrueNAS admin API, no extra Linux capabilities.
- Never the only holder of a secret. Anything it generates (repo passwords, recovery keys) also lands in the tool's own config or in the printed recovery kit.

## Security model
- Encryption happens on the owner's NAS (restic) before data leaves. Hosts store unreadable data.
- Tailscale is the pipe, not the trust. Peers pin each other's keys when pairing; pairing requires the owners of both NASes to approve while signed in.
- Tailscale access rules limit SpareRoom nodes to the storage port on each other.
- A hacked sender must not be able to destroy its existing backups on a host. Protection comes from the host's ZFS snapshots of each friend's dataset (daily, kept 30 days), which the sender can't touch. The sender keeps normal permissions so it can prune old versions itself; rest-server append-only mode isn't used because the host can't prune without the sender's encryption key.

## Tailscale: both setups supported
SpareRoom only needs a reachable address for each peer, so it works with either:
- **Separate tailnets (current group):** each person's SpareRoom machine joins their own tailnet, and Hosts use Tailscale machine sharing to share it with friends. Shared machines can't start connections back into the recipient's tailnet.
- **One shared tailnet:** all SpareRoom machines in one tailnet, restricted by access rules.

Constraints found:
- SpareRoom machines must be **user-owned, not tagged**. Tagged devices can't use machines shared from another tailnet.
- User-owned machines' logins expire after 180 days by default, so setup must **disable key expiry** and SpareRoom should warn if it's on.
- SpareRoom runs its own Tailscale machine, separate from any Tailscale already on the NAS, so only that machine is shared.

## Lost-password recovery
- Each restic repo gets two keys: the owner's password and a random recovery key.
- Recovery kit (PDF/paper) holds the recovery key plus what's needed to reconnect. Enough to restore without SpareRoom.
- Later: recovery key split into pieces (Shamir, 2 of 3) held by friends' SpareRoom instances. Recovery needs 2 friends to approve, then a 72-hour waiting period with an email alert to the owner that can cancel it.

## Stack
- Backend: Go
- UI: SvelteKit, served by the Go backend
- State: SQLite
- Packaging: TrueNAS app (Docker Compose, multiple services in one install)

## Phases
0. **Manual proof.** Tailscale + rest-server + Backrest between Judah's NAS and one friend's, no SpareRoom. Runbook: [phase0.md](phase0.md). Per-friend limits use ZFS child datasets with quotas, which likely removes the need for SFTPGo. This setup is also the documented fallback.
1. **Packaged data plane.** The three tools as one TrueNAS app, no SpareRoom yet. Friends can be protected from here on.
2. **Read-only SpareRoom.** Group dashboard and alerts.
3. **Setup and management.** Wizard, invites, pairing, space allocation.
4. **Recovery and verification.** Recovery kit, friend-held key pieces, test-restore button.
5. **Hardening.** Backups from ZFS snapshots, scheduled integrity checks, version compatibility between peers.

Tip: seed the first backup by USB drive in person, then send only changes over the network.

## Reference: PeerStash
[PeerStash](https://github.com/BPR02/PeerStash) (AGPL-3.0) solves a similar problem with Tailscale + restic + SFTPGo. We use it as a reference for ideas only. **Do not copy its code** unless SpareRoom also becomes AGPL.

Useful ideas to study:
- Per-friend SFTPGo users with hard quotas
- Tailscale setup with a short-lived API token that is revoked after use, tagged devices, ACL updates
- Share key that bundles public keys and an invite

Things we deliberately do differently:
- PeerStash gives peers full delete permissions with nothing behind them; we protect hosts with ZFS snapshots the sender can't touch.
- PeerStash runs everything in one privileged container (cron, sshd, tailscaled, daemon); we keep the control app separate and unprivileged.
- PeerStash rewrites the user's whole tailnet ACL (removes allow-all). We must warn before changing anyone's existing Tailscale rules.

## Open decisions
1. Alert channel: SMTP email vs Discord/ntfy webhook.
2. Storage server: rest-server + ZFS child datasets (leading) vs SFTPGo. Confirm in Phase 0.
3. Each person's data size, space offered, and upload speed.
4. Everyone is on TrueNAS 24.10 (Electric Eel) at the start; check app compatibility before anyone upgrades.
5. Name: "SpareRoom" is also a large UK flatshare site. Fine for private use; revisit before publishing publicly.
