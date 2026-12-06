<script lang="ts">
	import { onMount } from 'svelte';
	import { api, overview, type Overview, type Test } from '#lib/api.ts';
	import { ago, healthWord, size, title, when } from '#lib/format.ts';

	let o = $state<Overview | null>(null);
	let error = $state('');
	let notes = $state<Record<string, { kind: 'good' | 'bad'; text: string }>>({});
	let backrestUrl = $state('');

	async function load() {
		try {
			o = await overview();
		} catch (e) {
			error = (e as Error).message;
		}
	}
	load();

	// Backrest runs on port 9898 of the same NAS.
	onMount(() => (backrestUrl = `http://${location.hostname}:9898`));

	// While a test restore runs, check on it every few seconds.
	$effect(() => {
		if (!o?.backups?.some((b) => b.test.status === 'running')) return;
		const t = setInterval(load, 4000);
		return () => clearInterval(t);
	});

	async function runNow(plan: string) {
		try {
			await api('POST', `/backups/${plan}/run`);
			notes[plan] = { kind: 'good', text: 'Started. It runs in the background; check back in a while.' };
		} catch (e) {
			notes[plan] = { kind: 'bad', text: (e as Error).message };
		}
	}

	async function runTest(plan: string) {
		delete notes[plan];
		try {
			await api<Test>('POST', `/backups/${plan}/test`);
			await load();
		} catch (e) {
			notes[plan] = { kind: 'bad', text: (e as Error).message };
		}
	}

	function file(path: string) {
		return path.split('/').pop();
	}
</script>

<svelte:head><title>My backups · SpareRoom</title></svelte:head>

<header class="page-head rise">
	<p class="eyebrow">My backups</p>
	<h1>Your stuff, and where it lives</h1>
	<p class="sub">
		Each night your NAS encrypts your folders and sends the changes to a friend. They can't read any of it.
	</p>
</header>

{#if error}
	<div class="notice bad">{error}</div>
{:else if o}
	<div class="stack">
		{#each o.backups ?? [] as b, i (b.plan)}
			<article class="card rise" style="animation-delay: {i * 70}ms">
				<div class="section-head">
					<div>
						<p class="eyebrow">{b.managed ? 'Backup to' : 'Other Backrest plan'}</p>
						<h2>{b.managed ? `${title(b.friend)}'s spare room` : b.plan}</h2>
					</div>
					<span class="pill {b.health}"><span class="dot"></span>{healthWord[b.health]}</span>
				</div>

				<p class="status">{b.status}</p>

				<dl class="facts">
					<div><dt>Folders</dt><dd>{b.paths.map((p) => p.replace(/^\/userdata\//, '')).join(', ')}</dd></div>
					<div><dt>Last good backup</dt><dd>{b.lastGoodMs ? ago(b.lastGoodMs) : 'not yet'}</dd></div>
					<div><dt>Next backup</dt><dd>{b.nextMs ? when(b.nextMs) : '—'}</dd></div>
					<div><dt>Size</dt><dd>{b.protectedBytes ? size(b.protectedBytes) : '—'}</dd></div>
					<div><dt>Last 30 days</dt><dd>{b.success30d} ok · {b.failed30d} failed</dd></div>
				</dl>

				{#if b.managed}
					<div class="test">
						<div>
							<strong>Test restore</strong>
							{#if b.test.status === 'running'}
								<p class="muted">Restoring <code class="mono-chip">{file(b.test.path)}</code> from your latest backup…</p>
							{:else if b.test.status === 'ok'}
								<p class="ok">
									Passed {ago(b.test.at)}. <code class="mono-chip">{file(b.test.path)}</code> came back intact.
								</p>
							{:else if b.test.status === 'failed'}
								<p class="error">Failed {ago(b.test.at)}: {b.test.message}</p>
							{:else}
								<p class="muted">
									Never tested. A test pulls one real file back from {title(b.friend)}'s and checks it.
								</p>
							{/if}
						</div>
						<button class="btn ghost" onclick={() => runTest(b.plan)} disabled={b.test.status === 'running' || !b.lastGoodMs}>
							Run a test
						</button>
					</div>
				{/if}

				{#if notes[b.plan]}
					<div class="notice {notes[b.plan].kind}">{notes[b.plan].text}</div>
				{/if}

				<div class="row actions">
					<button class="btn" onclick={() => runNow(b.plan)}>Back up now</button>
					<a class="btn ghost" href={backrestUrl || undefined} target="_blank" rel="noreferrer">
						Restore files in Backrest
					</a>
				</div>
			</article>
		{:else}
			<div class="card">
				<h2>No backups yet</h2>
				<p class="muted">Get an invite code from a friend, then paste it on the <a href="/friends">Friends</a> page.</p>
			</div>
		{/each}

		<p class="faint">
			Test restores are saved in the <code class="mono-chip">spareroom/backrest/restore-tests</code> folder on this
			NAS. They're small and safe to delete.
		</p>
	</div>
{/if}

<style>
	.status {
		font-size: 1.05rem;
		margin: 0 0 1rem;
	}
	.facts {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(160px, 100%), 1fr));
		gap: 0.75rem 1.25rem;
		margin: 0 0 1rem;
	}
	.facts dt {
		font-size: 0.8rem;
		color: var(--ink-faint);
		text-transform: uppercase;
		letter-spacing: 0.08em;
		font-family: var(--mono);
	}
	.facts dd {
		margin: 0.15rem 0 0;
		font-weight: 700;
		overflow-wrap: anywhere;
	}
	.test {
		display: flex;
		justify-content: space-between;
		gap: 1rem;
		align-items: center;
		flex-wrap: wrap;
		border-top: 1px dashed var(--line);
		border-bottom: 1px dashed var(--line);
		padding: 0.8rem 0;
		margin-bottom: 1rem;
	}
	.test p {
		margin: 0.2rem 0 0;
	}
	.ok {
		color: var(--moss);
	}
	.actions {
		margin-top: 0.75rem;
	}
</style>
