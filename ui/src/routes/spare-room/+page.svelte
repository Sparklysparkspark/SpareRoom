<script lang="ts">
	import { spareRoom } from '#lib/mock.ts';
	import { fly } from 'svelte/transition';

	const poolFreeTB = 9.5;

	let total = $state(spareRoom.totalTB);
	let guests = $state(spareRoom.guests.map((g) => ({ ...g })));
	let saved = $state(true);

	const assigned = $derived(guests.reduce((s, g) => s + g.quotaTB, 0));
	const empty = $derived(Math.max(0, +(total - assigned).toFixed(1)));
	const used = $derived(guests.reduce((s, g) => s + g.usedTB, 0));

	function pct(g: { usedTB: number; quotaTB: number }) {
		return Math.min(100, Math.round((g.usedTB / g.quotaTB) * 100));
	}
	function level(p: number) {
		return p >= 90 ? 'warn' : 'good';
	}
	function maxFor(g: { id: string; quotaTB: number }) {
		return +(g.quotaTB + empty).toFixed(1);
	}
	function onChange() {
		saved = false;
	}
</script>

<header class="rise">
	<p class="eyebrow">My spare room</p>
	<h1>Space you give your friends</h1>
	<p class="sub">
		You've set aside <strong>{total} TB</strong> on this NAS. Each friend gets their own room with a
		hard size limit. Everything inside is locked with their password, so you can't see their files.
	</p>
</header>

<section class="card plan-card rise" style="animation-delay: 80ms">
	<div class="plan-head">
		<p class="eyebrow">Floor plan · {total} TB</p>
		<p class="mono summary">{used.toFixed(1)} TB used · {assigned.toFixed(1)} TB promised · {empty} TB free</p>
	</div>

	<div class="floorplan" role="img" aria-label="Floor plan of your spare room">
		{#each guests as g, i}
			{@const p = pct(g)}
			<div class="room {level(p)}" style="flex-grow: {g.quotaTB}; animation-delay: {150 + i * 100}ms">
				<div class="fill" style="height: {p}%"></div>
				<svg class="door" viewBox="0 0 40 40" aria-hidden="true">
					<path d="M2 38 L2 4" stroke="var(--ink)" stroke-width="2.5" />
					<path d="M2 4 A34 34 0 0 1 36 38" fill="none" stroke="var(--ink-faint)" stroke-width="1" stroke-dasharray="3 3" />
				</svg>
				<div class="room-label">
					<span class="room-name">{g.name}'s room</span>
					<span class="mono">{g.usedTB} / {g.quotaTB} TB</span>
					<span class="pct">{p}% full</span>
				</div>
			</div>
		{/each}
		{#if empty > 0}
			<div class="room empty" style="flex-grow: {empty}">
				<div class="room-label">
					<span class="room-name">Empty</span>
					<span class="mono">{empty} TB</span>
					<span class="pct">ready for a friend</span>
				</div>
			</div>
		{/if}
	</div>
</section>

<section class="controls">
	<div class="card rise" style="animation-delay: 200ms">
		<h2>Total space to share</h2>
		<p class="help">Your pool has {poolFreeTB} TB free. You can't go below what you've already promised.</p>
		<label class="slider">
			<input
				type="range"
				min={Math.ceil(assigned)}
				max={poolFreeTB}
				step="0.5"
				bind:value={total}
				oninput={onChange}
			/>
			<output class="mono">{total} TB</output>
		</label>
	</div>

	{#each guests as g, i}
		{@const p = pct(g)}
		<div class="card rise" style="animation-delay: {260 + i * 60}ms">
			<div class="guest-top">
				<h2>{g.name}</h2>
				{#if p >= 90}
					<span class="pill warn"><span class="dot"></span>Almost full</span>
				{:else}
					<span class="pill good"><span class="dot"></span>Plenty of room</span>
				{/if}
			</div>
			<p class="help">
				{#if p >= 90}
					{g.name} is using {p}% of their room. Give them more space, or they'll need to keep fewer old versions.
				{:else}
					{g.name} is using {g.usedTB} TB of their {g.quotaTB} TB.
				{/if}
			</p>
			<label class="slider">
				<input
					type="range"
					min={Math.ceil(g.usedTB * 2) / 2}
					max={maxFor(g)}
					step="0.1"
					bind:value={g.quotaTB}
					oninput={onChange}
				/>
				<output class="mono">{g.quotaTB.toFixed(1)} TB</output>
			</label>
		</div>
	{/each}
</section>

{#if !saved}
	<div class="savebar" transition:fly={{ y: 16, duration: 220 }}>
		<span>You have unsaved changes. Your friends will be told about their new limits.</span>
		<button class="btn" onclick={() => (saved = true)}>Save changes</button>
	</div>
{/if}

<section class="card safety rise" style="animation-delay: 420ms">
	<div class="shield" aria-hidden="true">
		<svg viewBox="0 0 40 40"><path d="M20 4 34 9v10c0 9-6 15-14 18C12 34 6 28 6 19V9z" fill="var(--moss-soft)" stroke="var(--moss)" stroke-width="2" /><path d="m14 20 4 4 8-9" fill="none" stroke="var(--moss)" stroke-width="2.4" stroke-linecap="round" /></svg>
	</div>
	<div>
		<h2>Safety net is on</h2>
		<p>
			Every night your NAS takes a snapshot of each friend's room and keeps it for 30 days. If a
			friend's NAS ever gets hacked and their backups here get wiped, you can roll their room back.
			Their NAS can't touch these snapshots.
		</p>
	</div>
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
	.sub strong {
		color: var(--ink);
	}
	h2 {
		font-size: 1.35rem;
	}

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

	.controls {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(260px, 100%), 1fr));
		gap: 1rem;
		margin-top: 1.5rem;
	}
	.guest-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.help {
		color: var(--ink-soft);
		font-size: 0.92rem;
		margin: 0.4rem 0 1rem;
		min-height: 2.8em;
	}
	.slider {
		display: flex;
		align-items: center;
		gap: 0.8rem;
	}
	.slider input {
		flex: 1;
		accent-color: var(--terracotta);
	}
	.slider output {
		min-width: 4.5rem;
		text-align: right;
		font-size: 1rem;
	}

	.savebar {
		position: sticky;
		bottom: 1rem;
		margin-top: 1rem;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		flex-wrap: wrap;
		padding: 0.8rem 1rem 0.8rem 1.25rem;
		border-radius: 999px;
		background: var(--ink);
		color: var(--paper);
		box-shadow: 0 12px 30px -10px rgba(0, 0, 0, 0.4);
		z-index: 5;
	}
	.savebar .btn {
		background: var(--terracotta);
		border-color: var(--terracotta);
	}

	.safety {
		margin-top: 1.5rem;
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 1rem;
		align-items: start;
	}
	.shield svg {
		width: 44px;
		height: 44px;
	}
	.safety p {
		color: var(--ink-soft);
		margin: 0.4rem 0 0;
		max-width: 70ch;
	}

	@media (max-width: 640px) {
		.floorplan {
			height: 200px;
		}
		.room {
			min-width: 0;
		}
		.room-label {
			margin: 0.3rem;
			padding: 0.3rem 0.4rem;
			font-size: 0.8rem;
		}
		.room-name {
			font-size: 0.95rem;
		}
		.door {
			display: none;
		}
		.savebar {
			border-radius: var(--radius);
		}
	}
</style>
