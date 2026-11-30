<script lang="ts">
	import { pendingRequests } from '#lib/mock.ts';

	let code = $state<string | null>(null);
	let copied = $state(false);
	let entered = $state('');
	let requests = $state(pendingRequests.map((r) => ({ ...r, status: 'pending' as 'pending' | 'approved' | 'declined' })));
	let planAccepted = $state(false);

	function makeCode() {
		const chars = 'ABCDEFGHJKMNPQRSTUVWXYZ23456789';
		const part = () => Array.from({ length: 4 }, () => chars[Math.floor(Math.random() * chars.length)]).join('');
		code = `SPARE-${part()}-${part()}`;
		copied = false;
	}

	async function copy() {
		if (!code) return;
		try {
			await navigator.clipboard.writeText(code);
		} catch {
			// clipboard can be blocked; the code is still visible
		}
		copied = true;
	}
</script>

<header class="rise">
	<p class="eyebrow">Friends</p>
	<h1>Invites and requests</h1>
	<p class="sub">
		Nobody can store anything with you until you say yes here, and nobody stores your stuff until they
		say yes on their own NAS.
	</p>
</header>

{#each requests as r, i}
	<section class="card request rise" class:resolved={r.status !== 'pending'} style="animation-delay: {60 + i * 60}ms">
		<div class="envelope" aria-hidden="true">
			<svg viewBox="0 0 48 36"><rect x="2" y="2" width="44" height="32" rx="3" fill="var(--terracotta-soft)" stroke="var(--terracotta)" stroke-width="2" /><path d="M2 5 24 21 46 5" fill="none" stroke="var(--terracotta)" stroke-width="2" /></svg>
		</div>
		<div class="req-body">
			{#if r.status === 'pending'}
				<p class="eyebrow">Request</p>
				<h2>{r.from} is asking for more room</h2>
				<p class="quote">“{r.message}”</p>
				<p class="detail">They want <strong>{r.askTB} TB more</strong> (1.5 TB to 2 TB). You have 2.5 TB free in your spare room.</p>
			{:else if r.status === 'approved'}
				<h2>You said yes to {r.from}</h2>
				<p class="detail">{r.from}'s room is now bigger. Their NAS picks up the change automatically.</p>
			{:else}
				<h2>You declined {r.from}'s request</h2>
				<p class="detail">They'll see a polite "not right now". You can invite them later.</p>
			{/if}
		</div>
		{#if r.status === 'pending'}
			<div class="req-actions">
				<button class="btn" onclick={() => (r.status = 'approved')}>Give {r.from} {r.askTB} TB more</button>
				<button class="btn ghost" onclick={() => (r.status = 'declined')}>Not right now</button>
			</div>
		{/if}
	</section>
{/each}

<div class="two-up">
	<section class="card rise" style="animation-delay: 140ms">
		<p class="eyebrow">Step 1 of pairing</p>
		<h2>Invite a friend</h2>
		<p class="help">Make a code and send it to your friend however you like. It works once and expires in 24 hours.</p>
		{#if code}
			<div class="code-box">
				<span class="code mono">{code}</span>
				<button class="btn ghost small" onclick={copy}>{copied ? 'Copied' : 'Copy'}</button>
			</div>
			<p class="fine">Waiting for them to enter it on their NAS…</p>
		{:else}
			<button class="btn" onclick={makeCode}>Make an invite code</button>
		{/if}
	</section>

	<section class="card rise" style="animation-delay: 200ms">
		<p class="eyebrow">Got a code?</p>
		<h2>Join a friend</h2>
		<p class="help">Paste the code your friend sent you. You'll see who it's from before anything happens.</p>
		<form class="join" onsubmit={(e) => e.preventDefault()}>
			<input
				class="mono"
				placeholder="SPARE-XXXX-XXXX"
				bind:value={entered}
				aria-label="Invite code"
				maxlength="15"
			/>
			<button class="btn" disabled={entered.length < 15}>Check code</button>
		</form>
	</section>
</div>

<section class="card plan rise" style="animation-delay: 260ms">
	<div class="plan-text">
		<p class="eyebrow">Suggestion</p>
		<h2>Jordan has been offline for 3 days</h2>
		<p class="help">
			If Jordan stays offline, SpareRoom suggests keeping your second copy at <strong>Alex's</strong>
			instead. Alex has 3 TB free, and Alex would need to agree on their NAS too.
		</p>
	</div>
	<div class="swap" aria-hidden="true">
		<span class="tag from">Jordan's</span>
		<span class="arrow">→</span>
		<span class="tag to">Alex's</span>
	</div>
	<button class="btn" class:ghost={planAccepted} onclick={() => (planAccepted = !planAccepted)}>
		{planAccepted ? 'Asked Alex ✓' : 'Ask Alex'}
	</button>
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
		max-width: 58ch;
		margin: 0;
	}
	h2 {
		font-size: 1.4rem;
	}
	.help {
		color: var(--ink-soft);
		margin: 0.4rem 0 1rem;
	}

	.request {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 1.2rem;
		align-items: center;
		margin-bottom: 1.25rem;
		border-left: 5px solid var(--terracotta);
	}
	.request.resolved {
		border-left-color: var(--moss);
	}
	.envelope svg {
		width: 52px;
	}
	.quote {
		font-family: var(--serif);
		font-size: 1.1rem;
		margin: 0.4rem 0;
	}
	.detail {
		margin: 0;
		color: var(--ink-soft);
	}
	.req-actions {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}

	.two-up {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(280px, 100%), 1fr));
		gap: 1rem;
	}
	.code-box {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.8rem;
		padding: 0.9rem 1rem;
		border: 2px dashed var(--terracotta);
		border-radius: 10px;
		background: var(--terracotta-soft);
	}
	.code {
		font-size: 1.3rem;
		letter-spacing: 0.08em;
	}
	.fine {
		font-size: 0.85rem;
		color: var(--ink-faint);
		margin: 0.6rem 0 0;
	}
	.small {
		padding: 0.35rem 0.85rem;
		font-size: 0.88rem;
	}
	.join {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	.join input {
		flex: 1;
		min-width: 0;
		padding: 0.6rem 0.9rem;
		border: 1.5px solid var(--line);
		border-radius: 999px;
		background: var(--paper);
		font-size: 1rem;
		text-transform: uppercase;
	}
	.join input:focus {
		outline: 2px solid var(--terracotta);
		outline-offset: 1px;
	}

	.plan {
		margin-top: 1.5rem;
		display: grid;
		grid-template-columns: 1fr auto auto;
		gap: 1.5rem;
		align-items: center;
	}
	.plan .help {
		margin-bottom: 0;
	}
	.swap {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-family: var(--serif);
	}
	.tag {
		padding: 0.35rem 0.8rem;
		border-radius: 8px;
		border: 1.5px solid var(--ink);
	}
	.tag.from {
		text-decoration: line-through;
		color: var(--ink-faint);
		border-color: var(--line);
	}
	.tag.to {
		background: var(--moss-soft);
	}
	.arrow {
		font-size: 1.4rem;
		color: var(--terracotta);
	}

	@media (max-width: 760px) {
		.request,
		.plan {
			grid-template-columns: 1fr;
		}
		.envelope {
			display: none;
		}
		.req-actions {
			flex-direction: row;
			flex-wrap: wrap;
		}
	}
</style>
