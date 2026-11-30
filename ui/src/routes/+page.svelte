<script lang="ts">
	import NeighborhoodMap from '#lib/components/NeighborhoodMap.svelte';
	import { people, healthWord, myCopies, flows } from '#lib/mock.ts';

	const friends = people.filter((p) => p.id !== 'judah');
	const goodCopies = myCopies.filter((c) => c.health === 'good').length;

	function roleFor(id: string) {
		const sendsToMe = flows.some((f) => f.from === id && f.to === 'judah');
		const holdsMine = flows.some((f) => f.from === 'judah' && f.to === id);
		if (sendsToMe && holdsMine) return 'You back up to each other';
		if (holdsMine) return 'Keeps a copy of your stuff';
		if (sendsToMe) return 'Keeps a copy at your place';
		return 'In the group';
	}

	let showHelp = $state(false);
</script>

<header class="hero rise">
	<p class="eyebrow">Saturday, November 28</p>
	<h1>Your stuff is safe.</h1>
	<p class="sub">
		You have <strong>{goodCopies} fresh copy</strong> at Sam's, last backed up 3 hours ago.
		One other copy is out of date.
	</p>
</header>

<section class="alert rise" style="animation-delay: 80ms">
	<div class="alert-icon" aria-hidden="true">!</div>
	<div class="alert-body">
		<h2>Jordan's NAS has been offline for 3 days</h2>
		<p>
			Your copy at Jordan's stopped updating on Wednesday. You're still covered by the copy at Sam's,
			so there's nothing urgent.
		</p>
		{#if showHelp}
			<ol class="help">
				<li>Send Jordan a message. Usually the NAS was unplugged or the power went out.</li>
				<li>If it's still down in a week, SpareRoom will suggest moving that copy somewhere else.</li>
			</ol>
		{/if}
	</div>
	<div class="alert-actions">
		<button class="btn ghost" onclick={() => (showHelp = !showHelp)}>
			{showHelp ? 'Got it' : 'What should I do?'}
		</button>
	</div>
</section>

<section class="card map-card rise" style="animation-delay: 140ms">
	<div class="section-head">
		<div>
			<p class="eyebrow">The neighborhood</p>
			<h2>Who backs up to whom</h2>
		</div>
		<span class="pill good"><span class="dot"></span>4 friends · 6 backups</span>
	</div>
	<NeighborhoodMap />
</section>

<section class="friends">
	{#each friends as f, i}
		<article class="card friend rise" style="animation-delay: {220 + i * 70}ms">
			<div class="friend-top">
				<h3>{f.name}</h3>
				<span class="pill {f.health}"><span class="dot"></span>{healthWord[f.health]}</span>
			</div>
			<p class="role">{roleFor(f.id)}</p>
			<p class="note">{f.note}</p>
			<p class="seen mono">{f.nas} · seen {f.lastSeen}</p>
		</article>
	{/each}
</section>

<style>
	.hero {
		margin-bottom: 1.75rem;
	}
	.hero h1 {
		font-size: clamp(2.4rem, 5vw, 3.6rem);
		line-height: 1.05;
		margin: 0.3rem 0 0.6rem;
	}
	.sub {
		font-size: 1.15rem;
		color: var(--ink-soft);
		max-width: 46ch;
		margin: 0;
	}
	.sub strong {
		color: var(--moss);
	}

	.alert {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 1rem;
		align-items: start;
		background: var(--brick-soft);
		border: 1px solid color-mix(in srgb, var(--brick) 25%, transparent);
		border-radius: var(--radius);
		padding: 1.1rem 1.25rem;
		margin-bottom: 1.5rem;
	}
	.alert-icon {
		width: 2rem;
		height: 2rem;
		border-radius: 50%;
		background: var(--brick);
		color: var(--paper);
		display: grid;
		place-items: center;
		font-family: var(--serif);
		font-size: 1.2rem;
	}
	.alert h2 {
		font-size: 1.2rem;
		color: var(--brick);
	}
	.alert p {
		margin: 0.3rem 0 0;
		color: var(--ink);
	}
	.help {
		margin: 0.6rem 0 0;
		padding-left: 1.2rem;
	}
	.help li {
		margin-bottom: 0.25rem;
	}

	.section-head {
		display: flex;
		justify-content: space-between;
		align-items: flex-end;
		gap: 1rem;
		flex-wrap: wrap;
		margin-bottom: 0.5rem;
	}
	.section-head h2 {
		font-size: 1.6rem;
	}
	.map-card {
		margin-bottom: 1.5rem;
	}

	.friends {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(240px, 100%), 1fr));
		gap: 1rem;
	}
	.friend-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.5rem;
	}
	.friend h3 {
		font-size: 1.4rem;
	}
	.role {
		margin: 0.5rem 0 0;
		font-weight: 700;
	}
	.note {
		margin: 0.15rem 0 0.8rem;
		color: var(--ink-soft);
	}
	.seen {
		margin: 0;
		color: var(--ink-faint);
		border-top: 1px dashed var(--line);
		padding-top: 0.6rem;
	}

	@media (max-width: 640px) {
		.alert {
			grid-template-columns: auto 1fr;
		}
		.alert-actions {
			grid-column: 1 / -1;
		}
	}
</style>
