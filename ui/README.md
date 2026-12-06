# SpareRoom UI

SvelteKit app, built to static files that the Go server embeds (see the root README).

```sh
npm install
npm run dev     # hot reload at http://localhost:5173
npm run check   # type check
npm run build   # writes build/, used by `go build` in the repo root
```

In dev, `/api` calls are proxied to the Go server at `http://127.0.0.1:8080` (override with `SPAREROOM_API`). `src/lib/api.ts` has the API client and types.
