<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '#lib/api.ts';

	let username = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		error = '';
		try {
			await api('POST', '/login', { username, password });
			goto('/');
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Sign in · SpareRoom</title></svelte:head>

<div class="wrap rise">
	<svg class="logo" viewBox="0 0 40 40" aria-hidden="true">
		<path d="M6 19 20 7l14 12v15H6z" fill="none" stroke="var(--moss)" stroke-width="2.2" stroke-linejoin="round" />
		<rect x="16.5" y="22" width="7" height="12" rx="1" fill="var(--terracotta)" />
	</svg>
	<h1>Spare<em>Room</em></h1>
	<p class="muted">Sign in with your <strong>Backrest</strong> username and password. One login for both.</p>

	<form class="card stack" onsubmit={submit}>
		<label class="field">
			Username
			<input type="text" autocomplete="username" bind:value={username} required />
		</label>
		<label class="field">
			Password
			<input type="password" autocomplete="current-password" bind:value={password} required />
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="btn" disabled={busy}>{busy ? 'Checking…' : 'Sign in'}</button>
	</form>

	<p class="faint">
		No Backrest login yet? Open Backrest on port 9898 of this NAS and create one first.
	</p>
</div>

<style>
	.wrap {
		max-width: 26rem;
		margin: 8vh auto 0;
		text-align: center;
	}
	.logo {
		width: 64px;
		height: 64px;
	}
	h1 {
		font-size: 2.6rem;
		margin: 0.4rem 0;
	}
	h1 em {
		font-style: normal;
		color: var(--terracotta);
	}
	form {
		text-align: left;
		margin: 1.5rem 0 1rem;
	}
</style>
