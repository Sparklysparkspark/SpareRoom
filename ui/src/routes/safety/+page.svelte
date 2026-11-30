<script lang="ts">
	import { recovery } from '#lib/mock.ts';

	const holding = recovery.pieces.filter((p) => p.holding).length;

	const checks = [
		{ ok: true, title: 'Recovery kit saved', body: `Printed on ${recovery.kitDate}. Keep it somewhere safe, like with your passport.`, action: 'Download again' },
		{ ok: true, title: 'You confirmed your password is saved', body: 'SpareRoom never sees your backup password, so it can only take your word for this.', action: null },
		{ ok: holding >= recovery.needed, title: `${holding} of 3 friends hold a recovery piece`, body: `Any ${recovery.needed} of them together can help you get back in. One alone can't.`, action: 'Ask Alex to hold one' },
		{ ok: true, title: "Tailscale won't log you out", body: 'Login expiry is off for spareroom-judah, so backups won\'t silently stop.', action: null },
		{ ok: false, title: "Jordan's Tailscale login will expire in 12 days", body: "When it does, Jordan's backups stop. Jordan needs to turn off key expiry in their Tailscale settings.", action: 'Send Jordan the steps' }
	];

	const timeline = [
		{ when: 'Day 0', title: 'You ask for help', body: 'On a new or reset NAS, install SpareRoom and choose "I lost my password".' },
		{ when: 'Day 0–1', title: 'Two friends approve', body: 'They get a request in their SpareRoom. They should call or text you first to make sure it\'s really you.' },
		{ when: 'Day 1–4', title: '72-hour waiting period', body: 'You get an email right away. If it wasn\'t you, one click cancels everything.' },
		{ when: 'Day 4', title: 'You\'re back in', body: 'The pieces combine, you choose a new password, and you can restore.' }
	];
</script>

<header class="rise">
	<p class="eyebrow">Safety & recovery</p>
	<h1>If you ever lose your password</h1>
	<p class="sub">
		Your backups are locked with a password only you know. That keeps them private, but it means
		a lost password would lock you out too. Here's what you've got in place.
	</p>
</header>

<section class="checks">
	{#each checks as c, i}
		<article class="card check rise" class:bad={!c.ok} style="animation-delay: {60 + i * 60}ms">
			<span class="mark" aria-hidden="true">{c.ok ? '✓' : '!'}</span>
			<div>
				<h2>{c.title}</h2>
				<p>{c.body}</p>
			</div>
			{#if c.action}
				<button class="btn ghost small">{c.action}</button>
			{/if}
		</article>
	{/each}
</section>

<section class="card pieces rise" style="animation-delay: 380ms">
	<div>
		<p class="eyebrow">Recovery pieces</p>
		<h2>Your key is split three ways</h2>
		<p class="help">
			Think of it like a torn treasure map: each friend holds a piece, and any {recovery.needed} pieces
			make the whole map. No one friend can unlock anything alone.
		</p>
	</div>
	<div class="shards" aria-label="Who holds a recovery piece">
		{#each recovery.pieces as p, i}
			<div class="shard" class:missing={!p.holding} style="--r: {(i - 1) * 7}deg">
				<svg viewBox="0 0 90 70" aria-hidden="true">
					<path
						d={i === 0
							? 'M4 6 L70 4 L62 30 L76 52 L8 66 Z'
							: i === 1
								? 'M14 4 L86 8 L80 62 L6 64 L18 34 Z'
								: 'M6 8 L86 4 L74 30 L84 64 L10 60 Z'}
						fill={p.holding ? 'var(--amber-soft)' : 'transparent'}
						stroke={p.holding ? 'var(--ink)' : 'var(--ink-faint)'}
						stroke-width="2"
						stroke-dasharray={p.holding ? '0' : '4 4'}
					/>
				</svg>
				<span>{p.name}</span>
				<small>{p.holding ? 'Holding' : 'Not yet'}</small>
			</div>
		{/each}
	</div>
</section>

<section class="card timeline-card rise" style="animation-delay: 440ms">
	<p class="eyebrow">How recovery works</p>
	<h2>Getting back in takes about 4 days, on purpose</h2>
	<p class="help">The wait is what stops someone who steals your email from getting into your backups.</p>
	<ol class="timeline">
		{#each timeline as t}
			<li>
				<span class="when mono">{t.when}</span>
				<strong>{t.title}</strong>
				<p>{t.body}</p>
			</li>
		{/each}
	</ol>
</section>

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
		max-width: 60ch;
		margin: 0;
	}
	h2 {
		font-size: 1.25rem;
	}
	.help {
		color: var(--ink-soft);
		margin: 0.4rem 0 0;
		max-width: 60ch;
	}
	.small {
		padding: 0.35rem 0.85rem;
		font-size: 0.88rem;
		white-space: nowrap;
	}

	.checks {
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
	}
	.check {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 1rem;
		align-items: center;
		padding: 1rem 1.25rem;
	}
	.check p {
		margin: 0.2rem 0 0;
		color: var(--ink-soft);
		font-size: 0.95rem;
	}
	.mark {
		width: 2rem;
		height: 2rem;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--moss);
		color: var(--paper);
		font-weight: 700;
	}
	.check.bad {
		background: var(--amber-soft);
		border-color: color-mix(in srgb, var(--amber) 40%, transparent);
	}
	.check.bad .mark {
		background: var(--amber);
		font-family: var(--serif);
	}

	.pieces {
		margin-top: 1.5rem;
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 2rem;
		align-items: center;
	}
	.shards {
		display: flex;
		gap: 0.5rem;
	}
	.shard {
		display: flex;
		flex-direction: column;
		align-items: center;
		transform: rotate(var(--r));
		transition: transform 0.25s ease;
	}
	.shard:hover {
		transform: rotate(0deg) translateY(-4px);
	}
	.shard svg {
		width: 86px;
	}
	.shard span {
		font-family: var(--serif);
		margin-top: 0.3rem;
	}
	.shard small {
		color: var(--ink-faint);
		font-size: 0.78rem;
	}
	.shard.missing span {
		color: var(--ink-faint);
	}

	.timeline-card {
		margin-top: 1.5rem;
	}
	.timeline {
		list-style: none;
		padding: 0;
		margin: 1.5rem 0 0;
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 1rem;
		position: relative;
	}
	.timeline::before {
		content: '';
		position: absolute;
		top: 0.7rem;
		left: 0;
		right: 0;
		border-top: 2px dashed var(--line);
	}
	.timeline li {
		position: relative;
		padding-top: 2rem;
	}
	.timeline li::before {
		content: '';
		position: absolute;
		top: 0.2rem;
		left: 0;
		width: 1rem;
		height: 1rem;
		border-radius: 50%;
		background: var(--card);
		border: 3px solid var(--terracotta);
	}
	.when {
		display: block;
		color: var(--terracotta);
		margin-bottom: 0.2rem;
	}
	.timeline p {
		margin: 0.3rem 0 0;
		color: var(--ink-soft);
		font-size: 0.92rem;
	}

	@media (max-width: 760px) {
		.pieces {
			grid-template-columns: 1fr;
		}
		.timeline {
			grid-template-columns: 1fr;
		}
		.timeline::before {
			top: 0;
			bottom: 0;
			left: 0.45rem;
			right: auto;
			border-top: none;
			border-left: 2px dashed var(--line);
		}
		.timeline li {
			padding: 0 0 0 2rem;
		}
		.check {
			grid-template-columns: auto 1fr;
		}
		.check .btn {
			grid-column: 2;
			justify-self: start;
		}
	}
</style>
