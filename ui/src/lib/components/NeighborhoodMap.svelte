<script lang="ts">
	import type { Health } from '#lib/api.ts';
	import { title } from '#lib/format.ts';

	// One arrow per backup: from the person backing up to the friend storing it.
	export interface Link {
		from: string;
		to: string;
		health: Health;
	}
	let { me, links }: { me: string; links: Link[] } = $props();

	const color: Record<Health, string> = {
		good: 'var(--moss)',
		warn: 'var(--amber)',
		bad: 'var(--brick)'
	};
	const rank: Record<Health, number> = { good: 0, warn: 1, bad: 2 };

	// Where friends' houses go, by how many friends there are. You are on the left.
	// labelAbove keeps arrows arriving from below from running into the name.
	type Spot = { x: number; y: number; labelAbove?: boolean };
	const layouts: Spot[][] = [
		[],
		[{ x: 640, y: 240 }],
		[{ x: 560, y: 110, labelAbove: true }, { x: 560, y: 370 }],
		[{ x: 420, y: 120, labelAbove: true }, { x: 690, y: 240 }, { x: 420, y: 375 }],
		[{ x: 420, y: 100, labelAbove: true }, { x: 690, y: 120, labelAbove: true }, { x: 690, y: 370 }, { x: 420, y: 390 }]
	];

	const people = $derived.by(() => {
		const others = [...new Set(links.flatMap((l) => [l.from, l.to]))].filter((n) => n !== me).sort();
		const layout =
			layouts[others.length] ??
			others.map((_, i) => ({ x: 420 + (i % 3) * 140, y: 90 + Math.floor(i / 3) * 140 }));
		const spots: Record<string, Spot> = { [me]: { x: 150, y: 240 } };
		others.forEach((n, i) => (spots[n] = layout[i]));

		return [me, ...others].map((id) => {
			const mine = links.filter((l) => l.from === id || l.to === id);
			const health = mine.reduce<Health>((w, l) => (rank[l.health] > rank[w] ? l.health : w), 'good');
			const storesMine = links.some((l) => l.from === me && l.to === id);
			const sendsHere = links.some((l) => l.from === id && l.to === me);
			const note =
				id === me
					? 'You'
					: storesMine && sendsHere
						? 'Both ways'
						: storesMine
							? 'Keeps your backup'
							: 'Backs up at yours';
			return { id, spot: spots[id], health, note };
		});
	});

	// Fit the drawing to the houses, so one friend doesn't leave a big empty map.
	const ys = $derived(people.map((p) => p.spot.y));
	const top = $derived(Math.min(...ys) - 110);
	const bottom = $derived(Math.max(...ys) + 110);

	let hovered = $state<string | null>(null);
	const R = 62; // keep arrows off the houses

	const paths = $derived.by(() => {
		const spots = Object.fromEntries(people.map((p) => [p.id, p.spot]));
		return links.map((f) => {
			const a = spots[f.from];
			const b = spots[f.to];
			const dx = b.x - a.x;
			const dy = b.y - a.y;
			const len = Math.hypot(dx, dy) || 1;
			const nx = -dy / len;
			const ny = dx / len;
			const bend = 34;
			const c = { x: (a.x + b.x) / 2 + nx * bend, y: (a.y + b.y) / 2 + ny * bend };
			const s = shorten(a, c, R);
			const e = shorten(b, c, R + 6);
			return { ...f, d: `M${s.x},${s.y} Q${c.x},${c.y} ${e.x},${e.y}` };
		});
	});

	function shorten(p: { x: number; y: number }, toward: { x: number; y: number }, by: number) {
		const dx = toward.x - p.x;
		const dy = toward.y - p.y;
		const l = Math.hypot(dx, dy) || 1;
		return { x: p.x + (dx / l) * by, y: p.y + (dy / l) * by };
	}

	function dim(f: { from: string; to: string }) {
		return hovered !== null && f.from !== hovered && f.to !== hovered;
	}
</script>

<figure class="map">
	<svg viewBox="0 {top} 840 {bottom - top}" role="img" aria-label="Map of who backs up to whom">
		<defs>
			{#each ['good', 'warn', 'bad'] as h}
				<marker id="arrow-{h}" viewBox="0 0 10 10" refX="7" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
					<path d="M0,0 L10,5 L0,10 z" fill={color[h as Health]} />
				</marker>
			{/each}
		</defs>

		<!-- street -->
		<path transform="translate(0 {bottom - 480})" d="M40,470 C260,450 580,490 800,465" fill="none" stroke="var(--line)" stroke-width="2" stroke-dasharray="1 9" stroke-linecap="round" />

		{#each paths as p}
			<path
				d={p.d}
				class="flow {p.health}"
				class:dim={dim(p)}
				stroke={color[p.health]}
				marker-end="url(#arrow-{p.health})"
			>
				<title>{title(p.from)} backs up to {title(p.to)}</title>
			</path>
		{/each}

		{#each people as person, i (person.id)}
			{@const s = person.spot}
			<g
				class="house"
				class:me={person.id === me}
				transform="translate({s.x},{s.y})"
				style="animation-delay: {150 + i * 90}ms"
				onmouseenter={() => (hovered = person.id)}
				onmouseleave={() => (hovered = null)}
				role="img"
				aria-label="{title(person.id)}: {person.note}"
			>
				<ellipse cx="0" cy="44" rx="58" ry="7" fill="rgba(29,38,32,.08)" />
				<path d="M-44,-4 L0,-44 L44,-4" fill="var(--card)" stroke="var(--ink)" stroke-width="2.4" stroke-linejoin="round" />
				<rect x="-36" y="-6" width="72" height="48" rx="3" fill="var(--card)" stroke="var(--ink)" stroke-width="2.4" />
				<rect x="-24" y="4" width="16" height="14" rx="2" class="window" fill={color[person.health]} />
				<rect x="6" y="12" width="14" height="30" rx="2" fill={person.id === me ? 'var(--terracotta)' : 'var(--paper-2)'} stroke="var(--ink)" stroke-width="1.6" />
				<text y={s.labelAbove ? -78 : 70} class="name">{title(person.id)}</text>
				<text y={s.labelAbove ? -58 : 90} class="note" fill={color[person.health]}>{person.note}</text>
			</g>
		{/each}
	</svg>

	<figcaption>
		<span><i class="sw good"></i>Backing up fine</span>
		<span><i class="sw warn"></i>Needs a look</span>
		<span><i class="sw bad"></i>Needs attention</span>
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
