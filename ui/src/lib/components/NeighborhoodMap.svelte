<script lang="ts">
	import { people, flows, type Health } from '#lib/mock.ts';

	// Where each house sits on the map
	// labelAbove keeps arrows arriving from below from running into the name
	const spots: Record<string, { x: number; y: number; labelAbove?: boolean }> = {
		judah: { x: 150, y: 240 },
		sam: { x: 420, y: 120, labelAbove: true },
		jordan: { x: 420, y: 375 },
		alex: { x: 690, y: 240 }
	};

	const color: Record<Health, string> = {
		good: 'var(--moss)',
		warn: 'var(--amber)',
		bad: 'var(--brick)'
	};

	let hovered = $state<string | null>(null);

	const R = 62; // keep arrows off the houses

	const paths = flows.map((f) => {
		const a = spots[f.from];
		const b = spots[f.to];
		const dx = b.x - a.x;
		const dy = b.y - a.y;
		const len = Math.hypot(dx, dy);
		const nx = -dy / len;
		const ny = dx / len;
		const bend = 34;
		const c = { x: (a.x + b.x) / 2 + nx * bend, y: (a.y + b.y) / 2 + ny * bend };
		const s = shorten(a, c, R);
		const e = shorten(b, c, R + 6);
		return {
			...f,
			d: `M${s.x},${s.y} Q${c.x},${c.y} ${e.x},${e.y}`
		};
	});

	function shorten(p: { x: number; y: number }, toward: { x: number; y: number }, by: number) {
		const dx = toward.x - p.x;
		const dy = toward.y - p.y;
		const l = Math.hypot(dx, dy);
		return { x: p.x + (dx / l) * by, y: p.y + (dy / l) * by };
	}

	function dim(f: { from: string; to: string }) {
		return hovered !== null && f.from !== hovered && f.to !== hovered;
	}
</script>

<figure class="map">
	<svg viewBox="0 0 840 480" role="img" aria-label="Map of who backs up to whom">
		<defs>
			{#each ['good', 'warn', 'bad'] as h}
				<marker id="arrow-{h}" viewBox="0 0 10 10" refX="7" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
					<path d="M0,0 L10,5 L0,10 z" fill={color[h as Health]} />
				</marker>
			{/each}
		</defs>

		<!-- street -->
		<path d="M40,470 C260,450 580,490 800,465" fill="none" stroke="var(--line)" stroke-width="2" stroke-dasharray="1 9" stroke-linecap="round" />

		{#each paths as p}
			<path
				d={p.d}
				class="flow {p.health}"
				class:dim={dim(p)}
				stroke={color[p.health]}
				marker-end="url(#arrow-{p.health})"
			>
				<title>{p.from} → {p.to}: last backup {p.lastBackup}</title>
			</path>
		{/each}

		{#each people as person, i}
			{@const s = spots[person.id]}
			<g
				class="house"
				class:offline={!person.online}
				class:me={person.id === 'judah'}
				transform="translate({s.x},{s.y})"
				style="animation-delay: {150 + i * 90}ms"
				onmouseenter={() => (hovered = person.id)}
				onmouseleave={() => (hovered = null)}
				role="img"
				aria-label="{person.name}: {person.note}"
			>
				<ellipse cx="0" cy="44" rx="58" ry="7" fill="rgba(29,38,32,.08)" />
				<path d="M-44,-4 L0,-44 L44,-4" fill="var(--card)" stroke="var(--ink)" stroke-width="2.4" stroke-linejoin="round" />
				<rect x="-36" y="-6" width="72" height="48" rx="3" fill="var(--card)" stroke="var(--ink)" stroke-width="2.4" />
				<rect x="-24" y="4" width="16" height="14" rx="2" class="window" fill={person.online ? color[person.health] : 'var(--ink-faint)'} />
				<rect x="6" y="12" width="14" height="30" rx="2" fill={person.id === 'judah' ? 'var(--terracotta)' : 'var(--paper-2)'} stroke="var(--ink)" stroke-width="1.6" />
				{#if !person.online}
					<text x="30" y="-30" class="zzz">z z</text>
				{/if}
				<text y={s.labelAbove ? -78 : 70} class="name">{person.name}</text>
				<text y={s.labelAbove ? -58 : 90} class="note" fill={color[person.health]}>{person.note}</text>
			</g>
		{/each}
	</svg>

	<figcaption>
		<span><i class="sw good"></i>Backing up fine</span>
		<span><i class="sw warn"></i>Needs a look</span>
		<span><i class="sw bad"></i>Not getting through</span>
		<span class="tip">Arrows point from the person backing up to the friend storing it. Hover a house to see just its arrows.</span>
	</figcaption>
</figure>

<style>
	.map {
		margin: 0;
	}
	svg {
		width: 100%;
		height: auto;
		display: block;
		overflow: visible;
	}

	.flow {
		fill: none;
		stroke-width: 2.6;
		stroke-linecap: round;
		transition: opacity 0.2s ease;
	}
	.flow.good,
	.flow.warn {
		stroke-dasharray: 7 9;
		animation: travel 1.6s linear infinite;
	}
	.flow.bad {
		stroke-dasharray: 2 7;
		opacity: 0.75;
	}
	.flow.dim {
		opacity: 0.12;
	}
	@keyframes travel {
		to {
			stroke-dashoffset: -32;
		}
	}

	.house {
		cursor: default;
		animation: pop 0.55s cubic-bezier(0.2, 0.9, 0.3, 1.3) both;
		transform-box: fill-box;
	}
	@keyframes pop {
		from {
			opacity: 0;
			translate: 0 14px;
		}
		to {
			opacity: 1;
			translate: 0 0;
		}
	}
	.house.offline {
		opacity: 0.6;
	}
	.window {
		filter: drop-shadow(0 0 6px currentColor);
	}
	.name {
		font-family: var(--serif);
		font-size: 20px;
		text-anchor: middle;
		fill: var(--ink);
	}
	.me .name {
		fill: var(--terracotta);
	}
	.note {
		font-family: var(--sans);
		font-size: 13px;
		font-weight: 700;
		text-anchor: middle;
	}
	.zzz {
		font-family: var(--mono);
		font-size: 13px;
		fill: var(--ink-faint);
	}

	figcaption {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.2rem;
		font-size: 0.85rem;
		color: var(--ink-soft);
		margin-top: 1rem;
	}
	figcaption span {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
	}
	.sw {
		width: 18px;
		height: 3px;
		border-radius: 2px;
	}
	.sw.good {
		background: var(--moss);
	}
	.sw.warn {
		background: var(--amber);
	}
	.sw.bad {
		background: var(--brick);
	}
	.tip {
		flex-basis: 100%;
		color: var(--ink-faint);
	}
</style>
