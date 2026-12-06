<script lang="ts">
	// A long code to send to a friend, with a copy button.
	import { copy } from '#lib/format.ts';

	let { code, label = 'Copy' }: { code: string; label?: string } = $props();
	let copied = $state(false);

	async function onCopy() {
		copied = await copy(code);
		setTimeout(() => (copied = false), 2000);
	}
</script>

<div class="codebox">
	<textarea readonly rows="3" onfocus={(e) => e.currentTarget.select()}>{code}</textarea>
	<button class="btn" type="button" onclick={onCopy}>{copied ? 'Copied' : label}</button>
</div>

<style>
	.codebox {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 0.6rem;
		align-items: start;
	}
	textarea {
		width: 100%;
		font-family: var(--mono);
		font-size: 0.78rem;
		word-break: break-all;
		resize: none;
		background: var(--paper);
		border: 1px dashed var(--ink-faint);
		border-radius: 10px;
		padding: 0.6rem 0.75rem;
		color: var(--ink);
	}
	@media (max-width: 520px) {
		.codebox {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
