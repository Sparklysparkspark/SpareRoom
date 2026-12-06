<script lang="ts">
	import { goto } from '$app/navigation';
	import { api, overview, type Overview } from '#lib/api.ts';
	import { copy, healthWord, makePassword, size, title } from '#lib/format.ts';

	let o = $state<Overview | null>(null);
	overview().then((v) => (o = v));

	type Check = { host: string; user: string; quotaBytes: number; needsPassword: boolean; rejoin: boolean };

	let code = $state('');
	let check = $state<Check | null>(null);
	let folders = $state<string[]>([]);
	let chosen = $state<string[]>([]);
	let password = $state('');
	let saved = $state(false);
	let error = $state('');
	let busy = $state(false);

	async function read(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			check = await api<Check>('POST', '/join/check', { code });
			folders = await api<string[]>('GET', '/folders');
			if (check.needsPassword && !password) password = makePassword();
		} catch (err) {
			error = (err as Error).message;
			check = null;
		} finally {
			busy = false;
		}
	}

	async function join(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			await api('POST', '/join', { code, folders: chosen, password });
			goto('/backups');
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}

	const name = (p: string) => p.split('/').pop();
	const backups = $derived(o?.backups?.filter((b) => b.managed) ?? []);
</script>

<svelte:head><title>Friends · SpareRoom</title></svelte:head>

<header class="page-head rise">
	<p class="eyebrow">Friends</p>
	<h1>Back up to a friend</h1>
	<p class="sub">
		When a friend gives you space, they send you an invite code. Paste it here, pick what to back up, and you're done.
	</p>
</header>

<div class="stack">
	{#if backups.length}
		<section class="card rise">
			<h2>You back up to</h2>
			<ul class="plain">
				{#each backups as b (b.plan)}
					<li>
						<strong>{title(b.friend)}</strong>
						<span class="pill {b.health}"><span class="dot"></span>{healthWord[b.health]}</span>
						<span class="muted">{b.status}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<section class="card rise" style="animation-delay: 80ms">
		<h2>1. Paste the invite code</h2>
		<form class="stack" onsubmit={read}>
			<textarea class="input mono" rows="3" bind:value={code} placeholder="SPAREROOM-INVITE-…" required></textarea>
			<div class="row"><button class="btn" disabled={busy || !code}>Read code</button></div>
		</form>
		{#if error && !check}<p class="error">{error}</p>{/if}
	</section>

	{#if check}
		<form class="card stack rise" onsubmit={join}>
			<h2>2. {title(check.host)} is giving you {size(check.quotaBytes)}</h2>
			{#if check.rejoin}
				<div class="notice warn">
					You already back up to {title(check.host)}. Using this code updates the connection (for example after they
					made a new invite). Your backups there are kept.
				</div>
			{/if}

			<fieldset>
				<legend>Which folders should go to {title(check.host)}'s?</legend>
				{#each folders as f (f)}
					<label class="check">
						<input type="checkbox" value={f} bind:group={chosen} />
						<span>{name(f)}</span>
					</label>
				{:else}
					<p class="muted">
						No folders found. Your folders are added in the SpareRoom app's settings in TrueNAS (the
						<code class="mono-chip">/userdata</code> lines).
					</p>
				{/each}
			</fieldset>

			{#if check.needsPassword}
				<div class="pw">
					<h3>3. Your backup password</h3>
					<p>
						This password locks your backups. <strong>Nobody can open them without it, including you.</strong>
						We made a strong one for you. Save it in your password manager now.
					</p>
					<p class="faint">
						Rebuilt your NAS and reconnecting? Type the backup password from your recovery kit here instead.
					</p>
					<div class="row">
						<input type="text" class="mono" bind:value={password} minlength="12" required />
						<button class="btn ghost" type="button" onclick={() => copy(password)}>Copy</button>
					</div>
					<label class="check">
						<input type="checkbox" bind:checked={saved} />
						<span>I saved this password somewhere safe.</span>
					</label>
					<p class="faint">Later, on the Safety page, you can print a recovery kit and give friends recovery pieces too.</p>
				</div>
			{:else}
				<p class="muted">Your backups to {title(check.host)} use the same password as your other backups.</p>
			{/if}

			{#if error}<p class="error">{error}</p>{/if}
			<div class="row">
				<button class="btn" disabled={busy || !chosen.length || (check.needsPassword && !saved)}>
					{busy ? `Connecting to ${title(check.host)}…` : 'Start backing up'}
				</button>
			</div>
			<p class="faint">Backups run every night at 1 AM. The first one can take days; it picks up where it left off.</p>
		</form>
	{/if}
</div>

<style>
	textarea {
		font-size: 0.82rem;
		word-break: break-all;
	}
	.plain {
		list-style: none;
		padding: 0;
		margin: 0.75rem 0 0;
		display: grid;
		gap: 0.6rem;
	}
	.plain li {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		align-items: center;
	}
	fieldset {
		border: 1px dashed var(--line);
		border-radius: 10px;
		padding: 0.75rem 1rem;
		display: grid;
		gap: 0.4rem;
	}
	legend {
		font-weight: 700;
		padding: 0 0.3rem;
	}
	.check {
		display: flex;
		gap: 0.55rem;
		align-items: center;
	}
	.check input {
		width: 1.1rem;
		height: 1.1rem;
		accent-color: var(--moss);
	}
	.pw {
		background: var(--amber-soft);
		border-radius: 10px;
		padding: 1rem 1.1rem;
		display: grid;
		gap: 0.6rem;
	}
	.pw p {
		margin: 0;
	}
	.pw .row input {
		flex: 1 1 16rem;
		width: auto;
	}
</style>
