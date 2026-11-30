# Phase 0: manual setup between two NASes

Goal: prove the data plane works on TrueNAS 24.10 (Electric Eel) with no SpareRoom code, between Judah's NAS and one friend's. Everything here is standard tools, and this setup doubles as the fallback if SpareRoom is ever broken.

Below, **Host** is the NAS storing a friend's backups and **Sender** is the NAS backing up. For a two-way pair, both people do both parts.

Placeholders to replace: `POOL` (your pool name), `judah` / `sam` (lowercase names, no spaces).

## What gets installed

One TrueNAS custom app named `spareroom`, with three containers:

| Container | Job | Reachable from |
|---|---|---|
| `tailscale` | Puts this app on your tailnet as its own machine (`spareroom-judah`). It is separate from any Tailscale already on your NAS. | Your tailnet + friends you share it with |
| `rest-server` | Stores friends' encrypted backups, one folder per friend, password per friend. Port 8000. | Through Tailscale only |
| `backrest` | Web UI that runs your own backups with restic. Port 9898. | Your LAN (and through Tailscale, protected by its login) |

`rest-server` and `backrest` share the `tailscale` container's network, so they can reach friends over Tailscale without the rest of your NAS being exposed.

## Step 1: datasets (both people)

In **Datasets**, create:

```
POOL/spareroom                     # parent
POOL/spareroom/tailscale           # Tailscale login state
POOL/spareroom/backrest            # Backrest config + data + cache
POOL/spareroom/incoming            # friends' backups live under here
POOL/spareroom/incoming/sam        # one child per friend you host
```

On each friend's child dataset (`incoming/sam`):
- **Quota** = the space you're giving that friend. Use *Quota*, not *Refquota*, so snapshots count against it too.
- **Periodic snapshot task** (Data Protection > Periodic Snapshot Tasks): daily, keep 30 days. This is the ransomware protection: if a friend's NAS is hacked and their backups on your box get deleted or scrambled, you can roll this dataset back. The friend's NAS can't touch these snapshots.

## Step 2: Tailscale auth key (both people, on your own tailnet)

In the Tailscale admin console > **Settings > Keys > Generate auth key**:
- Reusable: **off**
- Ephemeral: **off**
- Tags: **none** (tagged devices can't use machines shared from another tailnet)

Copy the key (`tskey-auth-...`). It's single use and only needed for the first start.

## Step 3: install the app (both people)

**Apps > Discover Apps > ⋮ > Install via YAML**, name it `spareroom`, paste the YAML below, and replace `POOL`, `judah`, the auth key, and the timezone.

```yaml
services:
  tailscale:
    image: tailscale/tailscale:stable    # pin an exact version in Phase 1
    hostname: spareroom-judah
    environment:
      TS_AUTHKEY: tskey-auth-REPLACE_ME
      TS_HOSTNAME: spareroom-judah
      TS_STATE_DIR: /var/lib/tailscale
      TS_USERSPACE: "false"
    volumes:
      - /mnt/POOL/spareroom/tailscale:/var/lib/tailscale
    devices:
      - /dev/net/tun:/dev/net/tun
    cap_add:
      - NET_ADMIN      # only this container gets extra permissions
    ports:
      - "9898:9898"    # Backrest UI on your LAN
    restart: unless-stopped

  rest-server:
    image: restic/rest-server:latest     # pin in Phase 1
    network_mode: service:tailscale
    environment:
      OPTIONS: "--private-repos"         # each friend can only see their own folder
    volumes:
      - /mnt/POOL/spareroom/incoming:/data
    depends_on: [tailscale]
    restart: unless-stopped

  backrest:
    image: garethgeorge/backrest:latest  # pin in Phase 1
    network_mode: service:tailscale
    environment:
      BACKREST_PORT: 0.0.0.0:9898
      BACKREST_DATA: /data/data
      BACKREST_CONFIG: /data/config/config.json
      XDG_CACHE_HOME: /data/cache
      TZ: America/Denver
    volumes:
      - /mnt/POOL/spareroom/backrest:/data
      - /mnt/POOL/photos:/userdata/photos:ro    # one line per dataset to back up, read-only
    depends_on: [tailscale]
    restart: unless-stopped
```

After it starts, in the Tailscale admin console:
1. Find `spareroom-judah` and choose **Disable key expiry**. Otherwise it logs out after 180 days and backups stop.
2. Note its `100.x.y.z` address.

## Step 4: share your SpareRoom machine (Host)

Admin console > `spareroom-judah` > **Share** > invite your friend's Tailscale account email. They accept.

What this does:
- Your friend's devices (including their `spareroom-sam`, which they own) can now connect *to* `spareroom-judah`.
- `spareroom-judah` **cannot** start connections into your friend's tailnet. Tailscale isolates shared machines that way.
- Nothing else on your NAS or tailnet is shared.

For two-way, the friend shares `spareroom-sam` with you too.

**Optional, recommended if you've customized your Tailscale access rules:** limit shared users to the backup port by adding this to your tailnet policy file, replacing the IP:

```jsonc
"hosts": { "spareroom-judah": "100.x.y.z" },
"grants": [
  { "src": ["autogroup:shared"], "dst": ["spareroom-judah"], "ip": ["tcp:8000"] }
]
```

If you still have the default allow-everything rule, shared users can reach every port on `spareroom-judah`. That's only rest-server (password per friend) and Backrest (has its own login), so it's acceptable for Phase 0. Phase 1 will close this off.

## Step 5: create the friend's storage login (Host)

In **System > Shell**:

```sh
sudo docker ps --format '{{.Names}}' | grep rest-server    # find the container name
sudo docker exec -it ix-spareroom-rest-server-1 create_user sam
```

Enter a strong password and send it to your friend through a password manager share or Signal, not plain email. The username must match the folder name (`incoming/sam`).

## Step 6: set up the backup (Sender)

Open Backrest at `http://<your-nas-ip>:9898`, create the Backrest admin login, then:

1. **Add Repo**
   - URI: `rest:http://100.x.y.z:8000/sam/main` (the Host's SpareRoom IP; the path must start with your username)
   - Environment: `RESTIC_REST_USERNAME=sam`, `RESTIC_REST_PASSWORD=<from step 5>`
   - **Password: your backup encryption password.** Store it in your password manager right now. Without it, this backup can't be decrypted. (The recovery key comes in Phase 4.)
2. **Add Plan**: paths `/userdata/...`, a schedule (nightly), and retention (e.g. 7 daily, 4 weekly, 12 monthly). Prune runs from here; the Host's ZFS snapshots cover you if something goes wrong.
3. Click **Backup Now** on a small folder first.

## Step 7: test before trusting it

- [ ] Small backup completes and shows up in Backrest.
- [ ] Restore a file to a scratch folder and confirm it opens.
- [ ] Host: `incoming/sam` shows data, and the files are unreadable (encrypted packs, no file names).
- [ ] Host: quota is enforced. Temporarily set a tiny quota and confirm the backup fails cleanly, then set it back.
- [ ] Stop the Host's app for an hour; confirm the Sender's next backup fails loudly and succeeds after restart.
- [ ] Note upload speed from a larger backup. That decides whether the first full backup needs a USB drive handoff.
- [ ] Confirm the rest-server container sees the child dataset contents (bind mounts of a parent dataset should include children; verify).
- [ ] Add a second rest-server user while running and confirm it works without restarting the container.

## Results

Fill in after the test:

- Upload speed (Sender to Host):
- Anything that broke on TrueNAS:
- Decision on storage server:
