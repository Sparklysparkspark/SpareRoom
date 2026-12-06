<script lang="ts">
	import NeighborhoodMap, { type Link } from '#lib/components/NeighborhoodMap.svelte';
	import { overview, type Overview } from '#lib/api.ts';
	import { ago, healthWord, size, title } from '#lib/format.ts';

	let o = $state<Overview | null>(null);
	let error = $state('');
	overview()
		.then((v) => (o = v))
		.catch((e) => (error = e.message));

	const today = new Date().toLocaleDateString(undefined, { weekday: 'long', month: 'long', day: 'numeric' });

	const backups = $derived(o?.backups?.filter((b) => b.managed) ?? []);
	const hosted = $derived(o?.hosted ?? []);
	const problems = $derived(o?.problems ?? []);
	const bad = $derived(problems.filter((p) => p.level === 'bad'));
	const good = $derived(backups.filter((b) => b.health === 'good'));

	const links = $derived<Link[]>([
		...backups.map((b) => ({ from: o!.name, to: b.friend, health: b.health })),
		...hosted.map((h) => ({ from: h.name, to: o!.name, health: h.health }))
	]);

	const summary = $derived.by(() => {
		const parts = [`You back up to ${backups.length === 1 ? '1 friend' : `${backups.length} friends`}`];
		if (good.length) parts[0] += `; the freshest copy is from ${ago(Math.max(...good.map((b) => b.lastGoodMs)))}`;
		parts[0] += '.';
		if (hosted.length) parts.push(`You keep backups for ${hosted.map((h) => title(h.name)).join(' and ')}.`);
		return parts.join(' ');
	});

	const headline = $derived.by(() => {
		if (!o) return '';
		if (backups.length === 0) return "Let's get your stuff backed up.";
		if (bad.length) return 'Something needs your attention.';
		if (good.length) return 'Your stuff is safe.';
		return 'Almost there.';
	});
</script>

<svelte:head><title>SpareRoom</title></svelte:head>

{#if error}
	<div class="notice bad">{error}</div>
{:else if o}
	<header class="page-head rise">
		<p class="eyebrow">{today}</p>
		<h1>{headline}</h1>
		<p class="sub">
			{#if backups.length === 0}
				Ask a friend for an invite code, then paste it on the <a href="/friends">Friends</a> page.
			{:else}
				{summary}
			{/if}
		</p>
	</header>

	{#if problems.length}
		<section class="problems rise" style="animation-delay: 80ms">
			{#each problems as p (p.key)}
				<a class="notice {p.level}" href={p.link}>
					<strong>{p.title}</strong>
					<p>{p.detail}</p>
				</a>
			{/each}
		</section>
	{/if}

	{#if links.length}
		<section class="card map-card rise" style="animation-delay: 140ms">
			<div class="section-head">
				<div>
					<p class="eyebrow">The neighborhood</p>
					<h2>Who backs up to whom</h2>
				</div>
			</div>
			<NeighborhoodMap me={o.name} {links} />
		</section>
	{/if}

	<section class="tiles">
		<a class="card tile rise" href="/backups" style="animation-delay: 200ms">
			<p class="eyebrow">My backups</p>
			{#each backups as b (b.plan)}
				<p class="line">
					<span class="pill {b.health}"><span class="dot"></span>{healthWord[b.health]}</span>
					at {title(b.friend)}'s
				</p>
			{:else}
				<p class="muted">None yet.</p>
			{/each}
		</a>
		<a class="card tile rise" href="/spare-room" style="animation-delay: 260ms">
			<p class="eyebrow">My spare room</p>
			{#each hosted as h (h.name)}
				<p class="line">
					<span class="pill {h.health}"><span class="dot"></span>{healthWord[h.health]}</span>
					{title(h.name)} · {size(h.usage.usedBytes)} of {size(h.quotaBytes)}
				</p>
			{:else}
				<p class="muted">You aren't storing anyone's backups yet.</p>
			{/each}
		</a>
		<a class="card tile rise" href="/safety" style="animation-delay: 320ms">
			<p class="eyebrow">Recovery</p>
			{#if o.split}
				<p class="line">
					<span class="pill good"><span class="dot"></span>Protected</span>
					pieces with {o.split.holders.map(title).join(', ')}
				</p>
			{:else if o.hasPassword}
				<p class="line"><span class="pill warn"><span class="dot"></span>Not yet</span> set up a way back in</p>
			{:else}
				<p class="muted">Set up after your first backup.</p>
			{/if}
		</a>
	</section>
{/if}

<style>
	.problems {
		display: grid;
		gap: 0.6rem;
		margin-bottom: 1.5rem;
	}
	.problems a {
		text-decoration: none;
		transition: transform 0.15s ease;
	}
	.problems a:hover {
		transform: translateX(3px);
	}
	.map-card {
		margin-bottom: 1.5rem;
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(240px, 100%), 1fr));
		gap: 1rem;
	}
	.tile {
		text-decoration: none;
		transition: transform 0.15s ease;
	}
	.tile:hover {
		transform: translateY(-2px);
	}
	.line {
		margin: 0.5rem 0 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
		align-items: center;
	}
</style>
