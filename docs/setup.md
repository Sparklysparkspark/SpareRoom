# Setting up SpareRoom

For TrueNAS 25.10 (Goldeye). 24.10 (Electric Eel) works the same way; the menus below are the same on both. Plan about 30 minutes per NAS. Everyone in the group does Steps 1 to 5 once on their own NAS; after that, everything happens in SpareRoom.

Words used below: the **host** stores a friend's backups; the **sender** backs up to a friend. Most people are both.

Placeholders: `POOL` is your pool name, `judah` and `sam` are lowercase short names.

## What gets installed

One TrueNAS custom app named `spareroom`, with four containers:

| Container | Job | Reachable from |
|---|---|---|
| `tailscale` | Puts the app on your tailnet as its own machine (`spareroom-judah`), separate from any Tailscale already on your NAS. | Your tailnet, plus friends you share it with |
| `rest-server` | Stores friends' encrypted backups: one folder and one login per friend. Port 8000. | Through Tailscale only |
| `backrest` | Runs your own backups with restic, on a schedule. Restores happen here. Port 9898. | Your home network |
| `spareroom` | The control panel: invites, status, alerts, test restores, recovery. Port 30880. | Your home network |

The first three are the backup system. SpareRoom only sets them up and watches them: stop or delete the `spareroom` container and backups and restores keep working.

## Step 1: datasets

In **Datasets**, create these (defaults are fine unless noted):

```
POOL/spareroom
POOL/spareroom/tailscale     # Tailscale login
POOL/spareroom/backrest      # Backrest settings, history, test restores
POOL/spareroom/app           # SpareRoom's own settings
POOL/spareroom/logins        # friends' storage logins (SpareRoom writes these)
POOL/spareroom/incoming      # friends' backups live under here
```

On `incoming`, if you'll host friends:
- **Quota for this dataset and all children**: everything you're willing to share, plus about 30% for snapshots. This caps the total.
- **Data Protection > Periodic Snapshot Tasks**: dataset `POOL/spareroom/incoming`, **recursive**, daily, keep 30 days. This is the ransomware protection: if a friend's NAS is hacked and their backups here get deleted or scrambled, you can roll their dataset back. Their NAS can't touch these snapshots.

Each friend later gets their own dataset inside `incoming`. SpareRoom tells you exactly what to create when you invite them. Create it before the friend uses the invite; SpareRoom's spare-room page warns if a friend's folder isn't its own dataset.

## Step 2: Tailscale auth key

Each person uses their own tailnet. (One shared tailnet works too.)

Tailscale admin console > **Settings > Keys > Generate auth key**:
- Reusable: **off**
- Ephemeral: **off**
- Tags: **none**. Tagged machines can't use machines shared from another tailnet.

Copy the key (`tskey-auth-...`). It's only used on the first start.

## Step 3: install the app

**Apps > Discover Apps > ⋮ > Install via YAML**, name it `spareroom`, and paste [`deploy/truenas/spareroom.yaml`](../deploy/truenas/spareroom.yaml). Replace the placeholders listed at its top: pool name, your name, the auth key, timezone, and the folders to back up (one `/userdata/...` line each).

**Right after it starts, before anything else:** open Backrest at `http://<nas-ip>:9898` and create its login. Until you do, whoever opens that page first sets it. SpareRoom uses this same login.
- Pick the **instance name** carefully (like `judah-nas`); it can't be changed later.
- Then in Backrest's **Settings > Authentication**, make sure **"Disable authentication" is unticked**. The first-run page can leave it ticked, which keeps Backrest open to anyone on your network. Changes save automatically ("All changes saved"), so the greyed-out save button is normal.
- Check: reload Backrest in a private window. It should ask for your password.

## Step 4: Tailscale settings

In the Tailscale admin console:
1. Find `spareroom-judah` and choose **Disable key expiry**. Otherwise it logs out after 180 days and backups stop.
2. Copy its `100.x.y.z` address.

**Recommended** if you host friends: limit what shared friends can reach to the storage port. Add to your tailnet policy file (Access controls), using your machine's address:

```jsonc
"hosts": { "spareroom-judah": "100.x.y.z" },
"grants": [
  { "src": ["autogroup:shared"], "dst": ["spareroom-judah"], "ip": ["tcp:8000"] }
]
```

If you still have the default allow-everything rule and skip this, friends can also reach Backrest's login page on that machine. It's protected by your Backrest password, but there's no reason to expose it. If you've edited your policy before, add these lines to it rather than replacing it.

## Step 5: sign in to SpareRoom

Open `http://<nas-ip>:30880` and sign in with your **Backrest** login. Then go to **Settings**:
- **Your name**: short and lowercase, like `judah`.
- **Tailscale address**: the `100.x.y.z` from Step 4.
- **Alert link**: install the free ntfy app on your phone, subscribe to a hard-to-guess topic (like `judah-spareroom-x7k2`), and paste `https://ntfy.sh/judah-spareroom-x7k2`. A Discord webhook link also works. Click **Send a test alert**.

## Hosting a friend

**My spare room > Give a friend space**: enter their name and how much space. SpareRoom makes their storage login and an invite code, and shows three steps, in this order:
1. Create their dataset **before** they use the invite (`incoming/sam`) with **Quota for this dataset** set to their space. (That's ZFS *refquota*: it counts only their current data, so deleting old versions frees space right away. Your snapshots are capped by the parent's quota instead.)
2. Share your `spareroom-judah` machine with them in Tailscale (**Machines > ⋯ > Share**), unless you're in the same tailnet.
3. Send them the invite code privately. It contains their password for your NAS.

To change their space later, edit their dataset's quota in TrueNAS. To stop hosting them, click **Remove**: their login is deleted at once, and their data stays until you delete the dataset.

## Backing up to a friend

**Friends > Paste the invite code**, pick folders, and (the first time only) save the backup password SpareRoom suggests in your password manager. SpareRoom adds the friend's storage and a nightly schedule to Backrest (1 AM, keeps 7 daily, 4 weekly, 12 monthly, 3 yearly versions), plus:
- weekly cleanup of expired versions,
- a monthly integrity check that reads back 5% of the stored data,
- alerts on failures, sent by Backrest itself.

If joining fails right after the invite was made, wait a minute: rest-server picks up new logins within 30 seconds.

Rebuilt your NAS? Paste the invite again (ask for a new one if needed) and type the backup password from your recovery kit instead of the suggested one. Your existing backups at the friend's are picked up.

The first backup can take days on a home upload. It resumes where it left off. For a large first backup, consider seeding it by USB drive in person.

## Safety & recovery

On **Safety & recovery**:
- **Print the recovery kit.** One page with your backup password and each friend's storage details. Enough to restore on any computer, without SpareRoom.
- **Give recovery pieces to 3 friends.** Any 2 rebuild your password. A friend releasing a piece triggers an alert to you and a 72-hour wait.
- **Hold friends' pieces** when they send them to you.

Then go to **My backups** and click **Run a test** once the first backup finishes.

Open SpareRoom by the NAS's IP address or a local name (like `truenas` or `truenas.local`). It refuses other names, which blocks websites from talking to it through DNS tricks. If you reach it through your own domain, add `SPAREROOM_HOSTNAMES: nas.example.com` to the `spareroom` container's environment.

## Before trusting it

- [ ] A backup finishes and **Run a test** passes.
- [ ] Host: `incoming/sam` fills up, and the files are unreadable (encrypted packs, no file names). Check in TrueNAS that the space shows on the `sam` dataset, not on `incoming` itself.
- [ ] Host: the quota is enforced. Temporarily set a tiny quota and confirm the backup fails cleanly, then set it back.
- [ ] Stop the `spareroom` container for a day; confirm backups still run on schedule.
- [ ] Stop the host's app for an hour; confirm the sender gets an alert, and the next backup succeeds after restart.
- [ ] Note the upload speed from a larger backup.

## Without SpareRoom (fallback)

Everything SpareRoom does can be done by hand, which is also how to keep going if SpareRoom ever breaks.

**Host: add a friend's login.** In **System > Shell**:

```sh
sudo docker exec -it ix-spareroom-rest-server-1 create_user sam
```

**Sender: add the backup in Backrest.**
1. **Add Repo**: URI `rest:http://100.x.y.z:8000/sam/main` (the host's address; the path starts with your username). Environment: `RESTIC_REST_USERNAME=sam` and `RESTIC_REST_PASSWORD=<password>`. Password: your backup password.
2. **Add Plan**: your `/userdata/...` folders, a nightly schedule, and a retention policy.

**Restore from a recovery kit on any computer:** join Tailscale (and have the friend share their machine with you), install Backrest or restic, add the repo as above with the kit's details, and restore.
