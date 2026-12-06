<script lang="ts">
	import CodeBox from '#lib/components/CodeBox.svelte';
	import { api, overview, type Hosted, type Overview } from '#lib/api.ts';
	import { healthWord, size, title } from '#lib/format.ts';

	let o = $state<Overview | null>(null);
	let error = $state('');
	const load = () =>
		overview()
			.then((v) => (o = v))
			.catch((e) => (error = e.message));
	load();

	const hosted = $derived(o?.hosted ?? []);

	// Size each room by the limit TrueNAS reports, or the promised size until the dataset exists.
	const limit = (h: Hosted) => h.usage.limitBytes || h.quotaBytes;
	const pct = (h: Hosted) => Math.min(100, Math.round((h.usage.usedBytes / Math.max(1, limit(h))) * 100));

	// Adding a friend
	let name = $state('');
	let gb = $state(500);
	let busy = $state(false);
	let formError = $state('');
	let invite = $state<{ who: string; code: string; dataset: string; gb: number; fresh: boolean } | null>(null);

	async function add(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		formError = '';
		try {
			const r = await api<{ invite: string; dataset: string }>('POST', '/hosted', { name, quotaGB: gb });
			invite = { who: name.trim().toLowerCase(), code: r.invite, dataset: r.dataset, gb, fresh: true };
			name = '';
			await load();
		} catch (err) {
			formError = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	async function reset(h: Hosted) {
		if (!confirm(`Make a new invite for ${title(h.name)}? Their old invite stops working, and they'll need to paste the new one.`)) return;
		try {
			const r = await api<{ invite: string; dataset: string }>('POST', `/hosted/${h.name}/reset`);
			invite = { who: h.name, code: r.invite, dataset: r.dataset, gb: Math.round(h.quotaBytes / 1e9), fresh: false };
		} catch (err) {
			error = (err as Error).message;
		}
	}

	async function remove(h: Hosted) {
		if (!confirm(`Stop storing ${title(h.name)}'s backups? Their backups to you stop right away. Their stored data stays until you delete the ${h.name} dataset in TrueNAS.`)) return;
		try {
			await api('POST', `/hosted/${h.name}/remove`);
			if (invite?.who === h.name) invite = null;
			await load();
		} catch (err) {
			error = (err as Error).message;
		}
	}
</script>

<svelte:head><title>My spare room · SpareRoom</title></svelte:head>

<header class="page-head rise">
	<p class="eyebrow">My spare room</p>
	<h1>Space you give your friends</h1>
	<p class="sub">
		Each friend gets their own room with a hard size limit. Everything inside is locked with their password,
		so you can't see their files, and nightly snapshots protect it even if their NAS gets hacked.
	</p>
</header>

{#if error}<div class="notice bad">{error}</div>{/if}

{#if o && hosted.length}
	<section class="card rise" style="animation-delay: 80ms">
		<div class="plan-head">
			<p class="eyebrow">Floor plan</p>
			<p class="mono summary">
				{size(hosted.reduce((s, h) => s + h.usage.usedBytes, 0))} used ·
				{size(hosted.reduce((s, h) => s + limit(h), 0))} promised
			</p>
		</div>
		<div class="floorplan" role="img" aria-label="Floor plan of your spare room">
			{#each hosted as h, i (h.name)}
				{@const p = pct(h)}
				<div class="room {p >= 90 ? 'warn' : 'good'}" style="flex-grow: {limit(h)}; animation-delay: {150 + i * 100}ms">
					<div class="fill" style="height: {p}%"></div>
					<svg class="door" viewBox="0 0 40 40" aria-hidden="true">
						<path d="M2 38 L2 4" stroke="var(--ink)" stroke-width="2.5" />
						<path d="M2 4 A34 34 0 0 1 36 38" fill="none" stroke="var(--ink-faint)" stroke-width="1" stroke-dasharray="3 3" />
					</svg>
					<div class="room-label">
						<span class="room-name">{title(h.name)}'s room</span>
						<span class="mono">{size(h.usage.usedBytes)} / {size(limit(h))}</span>
						<span class="pct">{p}% full</span>
					</div>
				</div>
			{/each}
		</div>
	</section>

	<section class="guests">
		{#each hosted as h, i (h.name)}
			<article class="card rise" style="animation-delay: {200 + i * 60}ms">
				<div class="section-head">
					<h2>{title(h.name)}</h2>
					<span class="pill {h.health}"><span class="dot"></span>{healthWord[h.health]}</span>
				</div>
				<p>{h.status}</p>
				{#if !h.usage.exists || !h.usage.ownDataset}
					<p class="faint">
						In TrueNAS, add a dataset named <code class="mono-chip">{h.name}</code> inside
						<code class="mono-chip">spareroom/incoming</code>, with "Quota for this dataset" set to
						{size(h.quotaBytes)}.
					</p>
				{/if}
				<p class="faint">
					To change their limit, edit the <code class="mono-chip">{h.name}</code> dataset's quota in TrueNAS.
				</p>
				<div class="row">
					<button class="btn ghost" onclick={() => reset(h)}>New invite</button>
					<button class="btn ghost danger" onclick={() => remove(h)}>Remove</button>
				</div>
			</article>
		{/each}
	</section>
{/if}

{#if invite}
	<section class="card invite rise">
		<p class="eyebrow">{invite.fresh ? 'New friend' : 'New invite'}</p>
		<h2>Three steps to finish with {title(invite.who)}</h2>
		<ol class="steps">
			{#if invite.fresh}
				<li>
					<strong>Make their room in TrueNAS first</strong> (before they use the invite, so their backups land
					inside it). Go to <em>Datasets</em>, select
					<code>{invite.dataset.replace(/\/[^/]+$/, '')}</code>, click <em>Add Dataset</em>, and name it
					<code>{invite.who}</code>. Under <em>Advanced Options</em> → <em>Quotas</em>, set
					<em>Quota for this dataset</em> to <code>{invite.gb} GB</code>. Save.
				</li>
				<li>
					<strong>Share your SpareRoom machine with them in Tailscale</strong> (skip if you're in the same tailnet).
					In the Tailscale admin console, open <em>Machines</em>, find your <code>spareroom-…</code> machine, click
					<em>⋯</em> → <em>Share…</em>, and invite their email.
				</li>
			{/if}
			<li>
				<strong>{invite.fresh ? 'Then send' : 'Send'} them this invite code privately</strong> (a text or Signal message, not a public chat). It
				contains their password for your NAS. They paste it on their SpareRoom's <em>Friends</em> page.
				<CodeBox code={invite.code} label="Copy invite" />
			</li>
		</ol>
		<p class="faint">The code isn't saved here. If it's lost, make a new invite; the old one stops working.</p>
	</section>
{/if}

<section class="card rise" style="animation-delay: 300ms">
	<h2>Give a friend space</h2>
	<p class="muted">Pick how much of your NAS they can use. You can change it later in TrueNAS.</p>
	<form class="addform" onsubmit={add}>
		<label class="field">
			Their name
			<input type="text" bind:value={name} placeholder="sam" required />
		</label>
		<label class="field">
			Space (GB)
			<input type="number" min="1" bind:value={gb} required />
		</label>
		<button class="btn" disabled={busy}>{busy ? 'Making invite…' : 'Make invite'}</button>
	</form>
	<p class="faint">{size(gb * 1e9)}. Leave room for their data to grow by about 30%.</p>
	{#if formError}<p class="error">{formError}</p>{/if}
</section>

<style>
	.plan-head {
		display: flex;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	.summary {
		margin: 0;
		color: var(--ink-soft);
	}

	.floorplan {
		display: flex;
		height: 260px;
		border: 6px solid var(--ink);
		border-radius: 4px;
		background: var(--paper);
		overflow: hidden;
	}
	.room {
		position: relative;
		flex-basis: 0;
		min-width: 90px;
		border-right: 4px solid var(--ink);
		transition: flex-grow 0.35s cubic-bezier(0.2, 0.8, 0.2, 1);
		animation: rise 0.6s ease both;
	}
	.room:last-child {
		border-right: none;
	}
	.fill {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		background: repeating-linear-gradient(
			45deg,
			color-mix(in srgb, var(--moss) 28%, transparent) 0 6px,
			color-mix(in srgb, var(--moss) 12%, transparent) 6px 12px
		);
		border-top: 2px solid var(--moss);
		transition: height 0.5s ease;
	}
	.room.warn .fill {
		background: repeating-linear-gradient(
			45deg,
			color-mix(in srgb, var(--amber) 35%, transparent) 0 6px,
			color-mix(in srgb, var(--amber) 15%, transparent) 6px 12px
		);
		border-top-color: var(--amber);
	}
	.room.empty {
		background-image: radial-gradient(var(--line) 1px, transparent 1px);
		background-size: 14px 14px;
	}
	.door {
		position: absolute;
		left: 8px;
		bottom: 0;
		width: 44px;
		height: 44px;
	}
	.room-label {
		position: relative;
		display: inline-flex;
		flex-direction: column;
		margin: 0.6rem;
		padding: 0.45rem 0.65rem;
		gap: 0.1rem;
		border-radius: 8px;
		background: color-mix(in srgb, var(--paper) 88%, transparent);
	}
	.room-name {
		font-family: var(--serif);
		font-size: 1.2rem;
	}
	.pct {
		font-size: 0.82rem;
		color: var(--ink-soft);
		font-weight: 700;
	}
	.room.warn .pct {
		color: #8a5d0c;
	}


	.guests {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(280px, 100%), 1fr));
		gap: 1rem;
		margin: 1rem 0;
	}
	.guests p {
		margin: 0 0 0.6rem;
	}
	.invite {
		margin: 1rem 0;
		border-color: var(--terracotta);
		border-width: 2px;
	}
	.invite h2 {
		margin: 0.2rem 0 1rem;
	}
	.invite :global(.codebox) {
		margin-top: 0.6rem;
	}
	.addform {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(200px, 100%), 1fr));
		gap: 1rem;
		align-items: end;
		margin: 1rem 0 0.5rem;
	}
	.addform .btn {
		justify-content: center;
		min-height: 2.9rem;
	}
	.danger:hover {
		background: var(--brick-soft);
		border-color: var(--brick);
		color: var(--brick);
	}
	section + section {
		margin-top: 1rem;
	}
</style>
