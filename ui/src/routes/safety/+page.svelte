<script lang="ts">
	import CodeBox from '#lib/components/CodeBox.svelte';
	import { api, ApiError, overview, type Held, type Overview } from '#lib/api.ts';
	import { title, when } from '#lib/format.ts';

	let o = $state<Overview | null>(null);
	let error = $state('');
	const load = () =>
		overview()
			.then((v) => (o = v))
			.catch((e) => (error = e.message));
	load();

	// ---- Recovery kit
	type Kit = {
		name: string;
		backupPassword: string;
		made: string;
		destinations: { friend: string; uri: string; username: string; password: string }[] | null;
	};
	let kitPw = $state('');
	let kit = $state<Kit | null>(null);
	let kitError = $state('');
	async function showKit(e: SubmitEvent) {
		e.preventDefault();
		kitError = '';
		try {
			kit = await api<Kit>('POST', '/safety/kit', { password: kitPw });
			kitPw = '';
		} catch (err) {
			kitError = (err as Error).message;
		}
	}

	// ---- Split into pieces
	const knownFriends = $derived(
		[
			...new Set([
				...(o?.backups ?? []).filter((b) => b.managed).map((b) => b.friend),
				...(o?.hosted ?? []).map((h) => h.name)
			])
		].filter((n) => n !== o?.name)
	);
	let holders = $state(['', '', '']);
	let splitPw = $state('');
	let pieces = $state<{ holder: string; code: string }[] | null>(null);
	let splitError = $state('');
	$effect(() => {
		// Suggest friends once they're known.
		if (holders.every((h) => !h) && knownFriends.length) {
			holders = [0, 1, 2].map((i) => knownFriends[i] ?? '');
		}
	});
	async function split(e: SubmitEvent) {
		e.preventDefault();
		splitError = '';
		if (o?.split && !confirm('Make new pieces? Your old pieces stop matching; send everyone their new one.')) return;
		try {
			const r = await api<{ pieces: { holder: string; code: string }[] }>('POST', '/safety/split', {
				password: splitPw,
				holders
			});
			pieces = r.pieces;
			splitPw = '';
			await load();
		} catch (err) {
			splitError = (err as Error).message;
		}
	}

	// ---- Pieces held for friends
	let holdCode = $state('');
	let holdMsg = $state<{ kind: 'good' | 'bad'; text: string } | null>(null);
	async function hold(e: SubmitEvent, replace = false) {
		e.preventDefault();
		try {
			const r = await api<{ owner: string }>('POST', '/safety/hold', { code: holdCode, replace });
			holdMsg = { kind: 'good', text: `Saved. You're now holding a piece for ${title(r.owner)}.` };
			holdCode = '';
			await load();
		} catch (err) {
			if (err instanceof ApiError && err.status === 409 && confirm(err.message + '\n\nReplace it?')) {
				return hold(e, true);
			}
			holdMsg = { kind: 'bad', text: (err as Error).message };
		}
	}
	async function release(h: Held) {
		const ok = confirm(
			`Only do this if ${title(h.owner)} asked you directly (call them, or talk in person).\n\n` +
				`${title(h.owner)} gets an alert now, and the piece unlocks in 72 hours. ` +
				`If someone is pretending to be them, that gives the real ${title(h.owner)} time to stop it.`
		);
		if (!ok) return;
		try {
			const r = await api<{ warning?: string }>('POST', `/safety/held/${h.id}/release`);
			if (r.warning) alert(r.warning);
			await load();
		} catch (err) {
			error = (err as Error).message;
		}
	}
	async function act(h: Held, what: 'cancel' | 'remove') {
		if (what === 'remove' && !confirm(`Delete the piece you hold for ${title(h.owner)}? Tell them, so they can make new pieces.`)) return;
		await api('POST', `/safety/held/${h.id}/${what}`).catch((e) => (error = e.message));
		await load();
	}

	// ---- Rebuild a lost password
	let combineCodes = $state(['', '', '']);
	let recovered = $state<{ owner: string; password: string } | null>(null);
	let combineError = $state('');
	async function combine(e: SubmitEvent) {
		e.preventDefault();
		combineError = '';
		try {
			recovered = await api<{ owner: string; password: string }>('POST', '/safety/combine', { codes: combineCodes });
		} catch (err) {
			combineError = (err as Error).message;
		}
	}
</script>

<svelte:head><title>Safety & recovery · SpareRoom</title></svelte:head>

<header class="page-head rise">
	<p class="eyebrow">Safety & recovery</p>
	<h1>If you ever lose your password</h1>
	<p class="sub">
		Your backup password locks everything. If your NAS dies, you'll need it to get your files back from a friend.
		Set up both ways back in below.
	</p>
</header>

{#if error}<div class="notice bad">{error}</div>{/if}

{#if o}
	<div class="stack">
		<!-- Recovery kit -->
		<section class="card rise no-print">
			<p class="eyebrow">Way back in #1</p>
			<h2>Print a recovery kit</h2>
			<p class="muted">
				One page with your backup password and how to reach each friend's copy. Keep it somewhere safe, like with
				your passport. With it, you (or family) can restore on any computer, even without SpareRoom.
			</p>
			{#if !o.hasPassword}
				<p class="faint">Available after you start backing up to a friend.</p>
			{:else if !kit}
				<form class="row" onsubmit={showKit}>
					<input type="password" bind:value={kitPw} placeholder="Your Backrest password" autocomplete="current-password" required />
					<button class="btn">Show my kit</button>
				</form>
				{#if kitError}<p class="error">{kitError}</p>{/if}
			{/if}
		</section>

		{#if kit}
			<section class="card kit">
				<div class="section-head">
					<div>
						<p class="eyebrow">SpareRoom recovery kit</p>
						<h2>{title(kit.name)}'s backups</h2>
					</div>
					<p class="faint">Made {when(kit.made)}</p>
				</div>

				<h3>Backup password</h3>
				<p class="secret">{kit.backupPassword}</p>

				<h3>Where your backups are</h3>
				{#each kit.destinations ?? [] as d (d.uri)}
					<dl>
						<dt>At {title(d.friend)}'s</dt>
						<dd>Repository: <span class="mono">{d.uri}</span></dd>
						<dd>Username: <span class="mono">{d.username}</span></dd>
						<dd>Password: <span class="mono">{d.password}</span></dd>
					</dl>
				{/each}

				<h3>To restore</h3>
				<ol class="steps">
					<li>Get onto Tailscale on any computer, and ask the friend to share their SpareRoom machine with you.</li>
					<li>
						Install Backrest (or restic). Add a repository with the address above, the backup password, and two
						environment variables: <code>RESTIC_REST_USERNAME</code> and <code>RESTIC_REST_PASSWORD</code> set to the
						username and password above.
					</li>
					<li>Browse the snapshots and restore what you need.</li>
				</ol>
				<div class="row no-print">
					<button class="btn" onclick={() => window.print()}>Print</button>
					<button class="btn ghost" onclick={() => (kit = null)}>Hide</button>
				</div>
			</section>
		{/if}

		<!-- Split into pieces -->
		<section class="card rise no-print" style="animation-delay: 80ms">
			<p class="eyebrow">Way back in #2</p>
			<h2>Give friends recovery pieces</h2>
			<p class="muted">
				Your password is cut into 3 pieces. Any 2 rebuild it; 1 alone is useless. If you lose the password, ask 2
				friends to release their pieces. Each release waits 72 hours and alerts you first, so nobody can do it behind
				your back.
			</p>
			<p class="faint">
				Honest limits: 2 friends who already store your backups could combine pieces without you. Pick people you'd
				trust with a spare house key.
			</p>
			{#if !o.split && o.hasPassword}
				<p class="faint">If you change your alert link later, make new pieces: each piece remembers the link it warns.</p>
			{/if}
			{#if o.split}
				<div class="notice good">
					Pieces given to {o.split.holders.map(title).join(', ')} on {when(o.split.at)}.
				</div>
			{/if}

			{#if !o.hasPassword}
				<p class="faint">Available after you start backing up to a friend.</p>
			{:else if !o.alertSet}
				<div class="notice warn">Turn on alerts in <a href="/settings">Settings</a> first, so you'd hear about a release.</div>
			{:else if pieces}
				<p><strong>Send each friend their own piece privately.</strong> They paste it on their SpareRoom Safety page.</p>
				{#each pieces as p (p.holder)}
					<div class="piece">
						<strong>For {title(p.holder)}</strong>
						<CodeBox code={p.code} label="Copy piece" />
					</div>
				{/each}
				<p class="faint">SpareRoom doesn't keep these. If one gets lost, make new pieces.</p>
			{:else}
				<form class="stack" onsubmit={split}>
					<div class="holders">
						{#each holders as _, i}
							<label class="field">
								Friend {i + 1}
								<input type="text" bind:value={holders[i]} placeholder="name" required />
							</label>
						{/each}
					</div>
					<div class="row">
						<input type="password" bind:value={splitPw} placeholder="Your Backrest password" autocomplete="current-password" required />
						<button class="btn">{o.split ? 'Make new pieces' : 'Make pieces'}</button>
					</div>
					{#if splitError}<p class="error">{splitError}</p>{/if}
				</form>
			{/if}
		</section>

		<!-- Holding pieces for friends -->
		<section class="card rise no-print" style="animation-delay: 140ms">
			<p class="eyebrow">For your friends</p>
			<h2>Pieces you hold</h2>
			{#each o.held ?? [] as h (h.id)}
				<div class="held">
					<div>
						<strong>{title(h.owner)}'s piece</strong>
						{#if h.ready}
							<p>Unlocked. Send this to {title(h.owner)}:</p>
							<CodeBox code={h.code ?? ''} label="Copy piece" />
						{:else if h.releaseFrom}
							<p class="muted">Release asked. Unlocks {when(h.releaseFrom)}. {title(h.owner)} was alerted.</p>
						{:else}
							<p class="muted">Held since {when(h.received)}.</p>
						{/if}
					</div>
					<div class="row">
						{#if h.releaseFrom}
							<button class="btn ghost" onclick={() => act(h, 'cancel')}>Cancel release</button>
						{:else}
							<button class="btn ghost" onclick={() => release(h)}>{title(h.owner)} lost their password</button>
						{/if}
						<button class="btn ghost" onclick={() => act(h, 'remove')}>Delete</button>
					</div>
				</div>
			{:else}
				<p class="muted">None yet. When a friend sends you a recovery piece, paste it here.</p>
			{/each}
			<form class="stack" onsubmit={hold}>
				<textarea class="input mono" rows="2" bind:value={holdCode} placeholder="SPAREROOM-PIECE-…" required></textarea>
				<div class="row"><button class="btn ghost">Keep this piece</button></div>
			</form>
			{#if holdMsg}<div class="notice {holdMsg.kind}">{holdMsg.text}</div>{/if}
		</section>

		<!-- Rebuilding -->
		<section class="card rise no-print" style="animation-delay: 200ms">
			<p class="eyebrow">Lost your password?</p>
			<h2>Rebuild it from pieces</h2>
			<p class="muted">Paste the pieces 2 friends sent back after their 72-hour wait.</p>
			<form class="stack" onsubmit={combine}>
				{#each combineCodes as _, i}
					<textarea class="input mono" rows="2" bind:value={combineCodes[i]} placeholder="Piece {i + 1}{i === 2 ? ' (optional)' : ''}"></textarea>
				{/each}
				<div class="row"><button class="btn ghost">Rebuild password</button></div>
			</form>
			{#if combineError}<p class="error">{combineError}</p>{/if}
			{#if recovered}
				<div class="notice good">
					<strong>{title(recovered.owner)}'s backup password</strong>
					<p class="secret">{recovered.password}</p>
					<p>Save it in your password manager, then make new pieces and a new kit.</p>
				</div>
			{/if}
		</section>
	</div>
{/if}

<style>
	.row input[type='password'] {
		flex: 1 1 14rem;
		width: auto;
	}
	.secret {
		font-family: var(--mono);
		font-size: 1.3rem;
		background: var(--paper);
		border: 1px dashed var(--ink-faint);
		border-radius: 10px;
		padding: 0.6rem 0.9rem;
		word-break: break-all;
		margin: 0.4rem 0 1rem;
	}
	.kit {
		border: 2px solid var(--ink);
	}
	.kit h3 {
		font-size: 1.15rem;
		margin-top: 1rem;
	}
	.kit dl {
		margin: 0.5rem 0 0.75rem;
	}
	.kit dt {
		font-weight: 700;
	}
	.kit dd {
		margin: 0.1rem 0 0 1rem;
		word-break: break-all;
	}
	.holders {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(150px, 100%), 1fr));
		gap: 0.75rem;
	}
	.piece,
	.held {
		border-top: 1px dashed var(--line);
		padding: 0.8rem 0;
		display: grid;
		gap: 0.5rem;
	}
	.held p {
		margin: 0.2rem 0 0;
	}
	textarea {
		font-size: 0.8rem;
		word-break: break-all;
	}
	@media print {
		.kit {
			box-shadow: none;
			border: none;
		}
	}
</style>
