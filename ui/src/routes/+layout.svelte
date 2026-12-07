<script lang="ts">
	// Fonts are bundled so the app works on a NAS without internet access.
	import '@fontsource/young-serif/latin-400.css';
	import '@fontsource/atkinson-hyperlegible/latin-400.css';
	import '@fontsource/atkinson-hyperlegible/latin-700.css';
	import '@fontsource/ibm-plex-mono/latin-400.css';
	import '#lib/global.css';
	import favicon from '#lib/assets/favicon.svg';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '#lib/api.ts';
	import { title } from '#lib/format.ts';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	// Ask the server who's signed in whenever the page changes.
	let session = $state<{ signedIn: boolean; name: string } | null>(null);
	$effect(() => {
		const path = page.url.pathname;
		api<{ signedIn: boolean; name: string }>('GET', '/session')
			.then((s) => {
				session = s;
				if (!s.signedIn && path !== '/login') goto('/login');
			})
			.catch(() => (session = { signedIn: false, name: '' }));
	});
	const bare = $derived(page.url.pathname === '/login');

	async function signOut() {
		await api('POST', '/logout').catch(() => {});
		goto('/login');
	}

	const nav = [
		{ href: '/', label: 'Home', hint: 'How everyone is doing' },
		{ href: '/backups', label: 'My backups', hint: 'Your stuff, and where it lives' },
		{ href: '/spare-room', label: 'My spare room', hint: 'Space you give friends' },
		{ href: '/friends', label: 'Friends', hint: 'Invites and requests' },
		{ href: '/safety', label: 'Safety & recovery', hint: 'If you lose your password' },
		{ href: '/settings', label: 'Settings', hint: 'Your name, address, alerts' }
	];

	let menuOpen = $state(false);
	const current = $derived(page.url.pathname);
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>SpareRoom</title>
</svelte:head>

<div class="shell" class:bare>
	{#if !bare}
	<aside class:open={menuOpen}>
		<a class="brand" href="/" onclick={() => (menuOpen = false)}>
			<svg viewBox="0 0 40 40" aria-hidden="true">
				<path d="M6 19 20 7l14 12v15H6z" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linejoin="round" />
				<rect x="16.5" y="22" width="7" height="12" rx="1" fill="var(--terracotta)" />
				<path d="M23.5 34a7 7 0 0 0-7-7" fill="none" stroke="var(--terracotta)" stroke-width="1.2" stroke-dasharray="2 2" />
			</svg>
			<span>Spare<em>Room</em></span>
		</a>

		<button class="menu-toggle" onclick={() => (menuOpen = !menuOpen)} aria-expanded={menuOpen}>
			{menuOpen ? 'Close' : 'Menu'}
		</button>

		<nav>
			{#each nav as item, i}
				<a
					href={item.href}
					class:active={current === item.href}
					onclick={() => (menuOpen = false)}
					style="animation-delay: {i * 50}ms"
					class="rise"
				>
					<span class="label">{item.label}</span>
					<span class="hint">{item.hint}</span>
				</a>
			{/each}
		</nav>

		<div class="footnote">
			{#if session?.name}
				<div class="node">
					<span class="dot live"></span>
					<span>Signed in as <strong>{title(session.name)}</strong></span>
				</div>
			{/if}
			<p>
				SpareRoom is just the control panel. Your backups keep running even when it's closed.
			</p>
			<button class="linkish" onclick={signOut}>Sign out</button>
		</div>
	</aside>
	{/if}

	<main>
		{#if bare || session?.signedIn}
			{@render children()}
		{/if}
	</main>
</div>

<style>
	.shell {
		display: grid;
		grid-template-columns: 270px 1fr;
		min-height: 100vh;
	}

	aside {
		position: sticky;
		top: 0;
		height: 100vh;
		padding: 1.75rem 1.25rem;
		display: flex;
		flex-direction: column;
		gap: 2rem;
		border-right: 1px solid var(--line);
		background: color-mix(in srgb, var(--paper) 80%, transparent);
		backdrop-filter: blur(6px);
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		text-decoration: none;
		color: var(--moss);
	}
	.brand svg {
		width: 40px;
		height: 40px;
	}
	.brand span {
		font-family: var(--serif);
		font-size: 1.55rem;
		color: var(--ink);
	}
	.brand em {
		font-style: normal;
		color: var(--terracotta);
	}

	.menu-toggle {
		display: none;
	}

	nav {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}
	nav a {
		display: flex;
		flex-direction: column;
		padding: 0.65rem 0.85rem;
		border-radius: 10px;
		text-decoration: none;
		border-left: 3px solid transparent;
		transition: background 0.15s ease;
	}
	nav a:hover {
		background: var(--paper-2);
	}
	nav a.active {
		background: var(--card);
		border-left-color: var(--terracotta);
		box-shadow: var(--shadow);
	}
	.label {
		font-weight: 700;
	}
	.hint {
		font-size: 0.82rem;
		color: var(--ink-soft);
	}

	.footnote {
		margin-top: auto;
		font-size: 0.82rem;
		color: var(--ink-soft);
		border-top: 1px dashed var(--line);
		padding-top: 1rem;
	}
	.footnote p {
		margin: 0.5rem 0 0;
	}
	.node {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		color: var(--ink);
	}
	.dot.live {
		width: 0.55rem;
		height: 0.55rem;
		border-radius: 50%;
		background: var(--moss);
		box-shadow: 0 0 0 0 var(--moss);
		animation: pulse 2.4s infinite;
	}
	@keyframes pulse {
		0% {
			box-shadow: 0 0 0 0 rgba(47, 93, 69, 0.45);
		}
		70% {
			box-shadow: 0 0 0 8px rgba(47, 93, 69, 0);
		}
		100% {
			box-shadow: 0 0 0 0 rgba(47, 93, 69, 0);
		}
	}
	.linkish {
		margin-top: 0.6rem;
		background: none;
		border: none;
		padding: 0;
		color: var(--ink-soft);
		text-decoration: underline;
	}
	.shell.bare {
		grid-template-columns: minmax(0, 1fr);
	}
	.shell.bare main {
		max-width: none;
	}

	main {
		padding: 2.5rem clamp(1rem, 4vw, 3.5rem) 4rem;
		max-width: 1180px;
		width: 100%;
		min-width: 0;
	}

	@media (max-width: 860px) {
		.shell {
			grid-template-columns: minmax(0, 1fr);
		}
		aside {
			position: sticky;
			height: auto;
			z-index: 10;
			flex-direction: row;
			flex-wrap: wrap;
			align-items: center;
			justify-content: space-between;
			padding: 0.9rem 1rem;
			gap: 0.75rem;
			border-right: none;
			border-bottom: 1px solid var(--line);
		}
		.menu-toggle {
			display: inline-block;
			border: 1.5px solid var(--ink);
			background: transparent;
			border-radius: 999px;
			padding: 0.35rem 0.9rem;
			font-weight: 700;
		}
		nav,
		.footnote {
			display: none;
			width: 100%;
		}
		aside.open nav,
		aside.open .footnote {
			display: flex;
		}
		aside.open .footnote {
			display: block;
		}
		main {
			padding-top: 1.5rem;
		}
	}
</style>
