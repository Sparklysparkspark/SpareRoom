import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// Read without Node's type definitions, which this project doesn't install.
const devApi = (globalThis as { process?: { env: Record<string, string | undefined> } }).process?.env
	.SPAREROOM_API;

export default defineConfig({
	plugins: [
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// Static files, embedded into the Go server binary at build time.
			adapter: adapter()
		})
	],
	server: {
		// For `npm run dev`: send API calls to a locally running Go server.
		proxy: { '/api': devApi ?? 'http://127.0.0.1:8080' }
	}
});
