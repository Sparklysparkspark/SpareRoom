<script lang="ts">
	import { myFolders, myCopies, healthWord } from '#lib/mock.ts';
	import { onMount } from 'svelte';

	// Backrest runs on the same NAS, port 9898. Pages are pre-built, so the
	// NAS address is only known once the page is open in the browser.
	let backrestUrl = $state('');
	onMount(() => {
		backrestUrl = `http://${location.hostname}:9898`; // Backrest serves plain HTTP
	});

	const total = myFolders.reduce((s, f) => s + f.sizeTB, 0);

	type Step = { text: string; done: boolean };
	let testing = $state(false);
	let steps = $state<Step[]>([]);
	let result = $state<string | null>(null);

	const script = [
		'Picking 5 random files from your backup',
		"Downloading them from Sam's",
		'Unlocking them with your password',
		'Checking they match the originals'
	];

	async function runTest() {
		testing = true;
		result = null;
		steps = [];
		for (const text of script) {
			steps.push({ text, done: false });
			await new Promise((r) => setTimeout(r, 900));
			steps[steps.length - 1].done = true;
		}
		result = 'All 5 files came back perfectly. Your backup at Sam\'s works.';
		testing = false;
	}
</script>

<header class="rise">
	<p class="eyebrow">My backups</p>
	<h1>What's protected</h1>
	<p class="sub">
		{total.toFixed(1)} TB of your stuff, locked with your password before it leaves this NAS.
		Your friends store it but can't open it.
	</p>
</header>

<section class="folders card rise" style="animation-delay: 60ms">
	<h2>Folders</h2>
	<ul>
		{#each myFolders as f}
			<li>
				<span class="folder-icon" aria-hidden="true"></span>
				<div>
					<strong>{f.name}</strong>
					<span class="mono path">{f.path}</span>
				</div>
				<span class="size mono">{f.sizeTB.toFixed(1)} TB</span>
			</li>
		{/each}
	</ul>
	<button class="btn ghost small">+ Add a folder</button>
</section>

<h2 class="section-title rise" style="animation-delay: 120ms">Where your copies live</h2>
<section class="copies">
	{#each myCopies as c, i}
		<article class="card copy {c.health} rise" style="animation-delay: {160 + i * 70}ms">
			<div class="copy-top">
				<h3>At {c.name}'s</h3>
				<span class="pill {c.health}"><span class="dot"></span>{healthWord[c.health]}</span>
			</div>
			<dl>
				<div><dt>Last backup</dt><dd>{c.lastBackup}</dd></div>
				<div><dt>Versions kept</dt><dd>{c.versions}</dd></div>
				<div><dt>Space used</dt><dd>{c.usedTB} TB</dd></div>
			</dl>
			{#if c.health === 'bad'}
				<p class="warn-text">Jordan's NAS is offline, so this copy is 3 days old.</p>
			{/if}
		</article>
	{/each}
</section>

<section class="card test rise" style="animation-delay: 300ms">
	<div class="test-intro">
		<div>
			<p class="eyebrow">Peace of mind</p>
			<h2>Test my backup</h2>
			<p>
				A backup you've never restored is just a hope. This pulls a few real files back from a
				friend and checks them. Nothing on your NAS changes.
			</p>
		</div>
		<button class="btn" onclick={runTest} disabled={testing}>
			{testing ? 'Testing…' : result ? 'Test again' : 'Run a test'}
		</button>
	</div>

	{#if steps.length}
		<ol class="steps">
			{#each steps as s}
				<li class:done={s.done}>
					<span class="tick" aria-hidden="true">{s.done ? '✓' : ''}</span>
					{s.text}
				</li>
			{/each}
		</ol>
	{/if}
	{#if result}
		<p class="result">{result}</p>
	{/if}
</section>

<p class="advanced rise" style="animation-delay: 360ms">
	Need to restore something or change the schedule? That happens in
	<a href={backrestUrl || undefined} target="_blank" rel="noreferrer">Backrest</a>, the tool that runs
	your backups. It works even if SpareRoom is off.
</p>

<style>
	header {
		margin-bottom: 1.5rem;
	}
	h1 {
		font-size: clamp(2.2rem, 4.5vw, 3.2rem);
		margin: 0.3rem 0 0.5rem;
	}
	.sub {
		color: var(--ink-soft);
		font-size: 1.1rem;
		max-width: 52ch;
		margin: 0;
	}
	h2 {
		font-size: 1.5rem;
	}
	.folders ul {
		list-style: none;
		padding: 0;
		margin: 1rem 0;
	}
	.folders li {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 0.9rem;
		align-items: center;
		padding: 0.7rem 0;
		border-bottom: 1px dashed var(--line);
	}
	.folders li div {
		display: flex;
		flex-direction: column;
	}
	.path {
		color: var(--ink-faint);
	}
	.size {
		font-size: 1rem;
	}
	.folder-icon {
		width: 28px;
		height: 22px;
		border: 2px solid var(--ink);
		border-radius: 3px 5px 5px 5px;
		position: relative;
		background: var(--amber-soft);
	}
	.folder-icon::before {
		content: '';
		position: absolute;
		top: -6px;
		left: -2px;
		width: 12px;
		height: 6px;
		border: 2px solid var(--ink);
		border-bottom: none;
		border-radius: 3px 3px 0 0;
		background: var(--amber-soft);
	}
	.small {
		padding: 0.4rem 0.9rem;
		font-size: 0.9rem;
	}

	.section-title {
		margin: 2rem 0 0.9rem;
	}
	.copies {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(260px, 100%), 1fr));
		gap: 1rem;
	}
	.copy {
		border-top: 4px solid var(--moss);
	}
	.copy.bad {
		border-top-color: var(--brick);
	}
	.copy-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	h3 {
		font-size: 1.35rem;
	}
	dl {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 0.5rem;
		margin: 1rem 0 0;
	}
	dt {
		font-size: 0.78rem;
		color: var(--ink-faint);
	}
	dd {
		margin: 0;
		font-weight: 700;
	}
	.warn-text {
		color: var(--brick);
		margin: 0.8rem 0 0;
		font-size: 0.92rem;
	}

	.test {
		margin-top: 2rem;
		background:
			repeating-linear-gradient(135deg, transparent 0 14px, rgba(47, 93, 69, 0.04) 14px 15px),
			var(--card);
	}
	.test-intro {
		display: flex;
		justify-content: space-between;
		gap: 1.5rem;
		align-items: center;
		flex-wrap: wrap;
	}
	.test-intro p:not(.eyebrow) {
		color: var(--ink-soft);
		max-width: 56ch;
		margin: 0.4rem 0 0;
	}
	.steps {
		list-style: none;
		padding: 0;
		margin: 1.25rem 0 0;
	}
	.steps li {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		padding: 0.35rem 0;
		color: var(--ink-soft);
		animation: rise 0.35s ease both;
	}
	.steps li.done {
		color: var(--ink);
	}
	.tick {
		width: 1.4rem;
		height: 1.4rem;
		border-radius: 50%;
		border: 2px solid var(--line);
		display: grid;
		place-items: center;
		font-size: 0.8rem;
		color: var(--paper);
	}
	.steps li:not(.done) .tick {
		border-top-color: var(--moss);
		animation: spin 0.8s linear infinite;
	}
	.done .tick {
		background: var(--moss);
		border-color: var(--moss);
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}
	.result {
		margin: 1rem 0 0;
		padding: 0.8rem 1rem;
		border-radius: 10px;
		background: var(--moss-soft);
		color: var(--moss);
		font-weight: 700;
	}
	.advanced {
		margin-top: 1.5rem;
		color: var(--ink-soft);
		font-size: 0.92rem;
	}
</style>
