<script lang="ts">
	import { api } from '#lib/api.ts';

	let name = $state('');
	let tailscaleAddr = $state('');
	let alertUrl = $state('');
	let loaded = $state(false);
	let message = $state<{ kind: 'good' | 'bad'; text: string } | null>(null);
	let busy = $state(false);

	api<{ name: string; tailscaleAddr: string; alertUrl: string }>('GET', '/settings').then((s) => {
		({ name, tailscaleAddr, alertUrl } = s);
		loaded = true;
	});

	async function save(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		message = null;
		try {
			const r = await api<{ piecesStale?: boolean }>('POST', '/settings', { name, tailscaleAddr, alertUrl });
			message = r.piecesStale
				? {
						kind: 'good',
						text: 'Saved. Because the alert link changed, make new recovery pieces on the Safety page: the old ones would warn the old link.'
					}
				: { kind: 'good', text: 'Saved.' };
		} catch (err) {
			message = { kind: 'bad', text: (err as Error).message };
		} finally {
			busy = false;
		}
	}

	async function testAlert() {
		message = null;
		try {
			await api('POST', '/settings', { name, tailscaleAddr, alertUrl }); // test what's typed, not the old link
			await api('POST', '/alerts/test');
			message = { kind: 'good', text: 'Saved, and a test alert was sent. Check your phone or chat.' };
		} catch (err) {
			message = { kind: 'bad', text: (err as Error).message };
		}
	}
</script>

<svelte:head><title>Settings · SpareRoom</title></svelte:head>

<header class="page-head rise">
	<p class="eyebrow">Settings</p>
	<h1>About this NAS</h1>
	<p class="sub">Friends see your name in invites. The address is how their NAS reaches yours.</p>
</header>

{#if loaded}
	<form class="card stack rise" onsubmit={save}>
		<label class="field">
			Your name
			<span class="hint">Short and lowercase, like <code class="mono-chip">judah</code>. Friends see it.</span>
			<input type="text" bind:value={name} placeholder="judah" />
		</label>

		<label class="field">
			This SpareRoom's Tailscale address
			<span class="hint">
				In the Tailscale admin console, find the machine named <code class="mono-chip">spareroom-…</code>
				and copy its address. It starts with <code class="mono-chip">100.</code>
			</span>
			<input type="text" bind:value={tailscaleAddr} placeholder="100.101.102.103" />
		</label>

		<label class="field">
			Alert link
			<span class="hint">
				Where to send a warning when something goes wrong. Easiest: install the free
				<strong>ntfy</strong> app on your phone, subscribe to a hard-to-guess topic name, and paste
				<code class="mono-chip">https://ntfy.sh/your-topic-name</code> here. A Discord webhook link works too.
				Backrest uses this link directly too, so failed backups still alert you if SpareRoom is off.
			</span>
			<input type="url" bind:value={alertUrl} placeholder="https://ntfy.sh/judah-spareroom-x7k2" />
		</label>

		{#if message}
			<div class="notice {message.kind}" role="status">{message.text}</div>
		{/if}

		<div class="row">
			<button class="btn" disabled={busy}>{busy ? 'Saving…' : 'Save'}</button>
			<button class="btn ghost" type="button" onclick={testAlert} disabled={!alertUrl}>Send a test alert</button>
		</div>
	</form>
{/if}
