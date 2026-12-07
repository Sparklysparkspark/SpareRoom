# SpareRoom plan

Buddy backup network for a small group of friends with TrueNAS SCALE boxes. Each person sets aside space ("a spare room") on their NAS for friends' encrypted backups, and backs their own data up to one or more friends.

## Core rule: SpareRoom is a control plane only

The SpareRoom app sets things up, watches them, and explains status in plain language. It is never in the path of a backup or a restore.

- **Data plane** (standard tools, keep running if SpareRoom is stopped or deleted):
  - Tailscale: private network between the NASes
  - Storage server for friends' backups: rest-server, with a ZFS dataset (and quota) per friend
  - Backrest (restic): schedules, encrypts, and runs this NAS's own backups
- **Control plane** (SpareRoom, separate container): setup wizard, invites and pairing, space allocation, group dashboard, alerts, test restores, recovery helper.

Acceptance test for every feature: stop the SpareRoom container. Backups must still run on schedule, and restores must still work through Backrest's own UI.

### Guardrails for the SpareRoom container
- Writes only the standard config of the data-plane tools: Backrest through its own API (signed in with the owner's Backrest login), and rest-server's htpasswd file. No SpareRoom-specific formats in the data path.
- ZFS datasets and quotas are created by the owner in TrueNAS, following steps SpareRoom shows, because SpareRoom has no TrueNAS API access. SpareRoom checks the result (dataset exists, is its own filesystem, its size limit).
- No Docker socket, no TrueNAS admin API, no extra Linux capabilities.
- Never the only holder of a secret. Anything it generates (repo passwords, recovery keys) also lands in the tool's own config or in the printed recovery kit.

## Security model
- Encryption happens on the owner's NAS (restic) before data leaves. Hosts store unreadable data.
- Tailscale is the pipe, not the trust. Pairing needs both owners to act while signed in to their own SpareRoom: the host makes an invite (which creates the friend's storage login), and the friend pastes it. The NASes never talk to each other directly; a friend's NAS only ever reaches the host's rest-server.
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
- All of a person's SpareRoom backups share one backup password. It lives in Backrest's config (where restic needs it anyway); SpareRoom never stores it.
- **Recovery kit:** a printable page with the backup password and each friend's storage details. Enough to restore without SpareRoom.
- **Recovery pieces:** the password is split with Shamir's Secret Sharing into 3 pieces, any 2 of which rebuild it. The owner sends one piece to each of 3 friends, who paste it into their SpareRoom. Releasing a piece starts a 72-hour wait and immediately alerts the owner through their alert link, so an impostor asking a friend can be caught.
- Honest limit: the 72-hour wait is enforced by the friend's SpareRoom, not by cryptography. Two friends who store your backups could combine their pieces without you. The design protects against social engineering and lost passwords, not against two colluding friends.
- An earlier idea was a second restic key per repo. Dropped: restic would need to run outside Backrest to add it, and one password plus a kit and pieces covers the same cases.

## Stack
- Backend: Go
- UI: SvelteKit, served by the Go backend
- State: one small JSON file (settings, hosted friends, held pieces). Nothing in it is needed to back up or restore.
- Packaging: TrueNAS app (Docker Compose, multiple services in one install)

## Phases
0. **Manual proof.** Done on paper; the by-hand steps are kept in [setup.md](setup.md#without-spareroom-fallback) as the fallback. Still to run on two real NASes.
1. **Packaged data plane.** Done: [`deploy/truenas/spareroom.yaml`](../deploy/truenas/spareroom.yaml) installs Tailscale, rest-server, Backrest and SpareRoom as one TrueNAS app.
2. **Read-only SpareRoom.** Done: dashboard (own backups from Backrest's summary API, friends' backups from file times and dataset sizes) and alerts (ntfy or Discord). Alerts come from two places: Backrest's own hooks for failures (work without SpareRoom), and SpareRoom's half-hourly check for silence (missed backups, a friend's backups stopping, a full room), at most once a day per problem.
3. **Setup and management.** Done: sign-in, settings, invites, joining, space limits (dataset steps plus checks), new invite, remove friend.
4. **Recovery and verification.** Done: recovery kit, recovery pieces with the 72-hour release, rebuilding, and a test-restore button that restores one random real file from the latest backup.
5. **Hardening.** Partly done:
   - Done: scheduled integrity checks (monthly, reads back 5% of data), weekly prune, versioned invite and piece codes that refuse unknown versions, pinned image versions.
   - Not done: backing up from ZFS snapshots instead of live files. Backrest can't make snapshots without host access, which the guardrails rule out. Live backups are fine for photos and documents; databases or VM disks would need it.

Verified against real Backrest v1.14.1 and rest-server 0.14.0 in Docker (invite, join, backup, test restore, kit, alert hooks, rejoining after a rebuild). Not yet run on TrueNAS. To confirm there: TrueNAS accepts the install file's `rslave` mounts and `host-gateway`, and a friend's dataset created while the app runs is visible inside the rest-server container.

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
1. Each person's data size, space offered, and upload speed.
2. Target is TrueNAS 25.10 (Goldeye; Docker Engine 28.3). Its release notes list no changes affecting custom YAML apps, host-gateway, or bind mounts, but it is not yet run on a real NAS. Anyone still on 24.10 should upgrade through 25.04 first (TrueNAS requires each major step).
3. Name: "SpareRoom" is also a large UK flatshare site. Fine for a friends' tool; revisit before promoting it.
4. License: none chosen yet.

Decided: alerts go to an ntfy topic or a Discord webhook (no email server needed; ntfy can forward to email). Storage is rest-server with a ZFS dataset per friend; SFTPGo isn't needed.
