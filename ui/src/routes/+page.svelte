<script lang="ts">
	import { onMount } from 'svelte';
	import type { PageData } from './$types';
	import { apiUrlBrowser } from '$lib/apiPublic';

	let { data } = $props<{ data: PageData }>();

	let healthFromBrowser = $state<string>('…');

	onMount(async () => {
		const pub = apiUrlBrowser();
		const url = pub ? `${pub}/health` : '/health';
		try {
			const r = await fetch(url);
			const t = await r.text();
			healthFromBrowser = r.ok ? t : `HTTP ${r.status}: ${t}`;
		} catch (e) {
			healthFromBrowser = e instanceof Error ? e.message : String(e);
		}
	});
</script>

<main class="mx-auto max-w-xl space-y-4 p-8 font-sans">
	<h1 class="text-2xl font-semibold">ainym</h1>
	<p class="text-slate-600">
		SvelteKit UI (standalone) talking to the Go API. Dev uses a Vite proxy for <code class="rounded bg-slate-100 px-1">/health</code> and
		<code class="rounded bg-slate-100 px-1">/api</code>.
	</p>
	<dl class="space-y-2 text-sm">
		<dt class="font-medium text-slate-800">Go API (SSR via API_URL)</dt>
		<dd class="rounded border border-slate-200 bg-slate-50 p-2 font-mono">{data.healthFromGoSSR}</dd>
		<dt class="font-medium text-slate-800">Go API (browser)</dt>
		<dd class="rounded border border-slate-200 bg-slate-50 p-2 font-mono">{healthFromBrowser}</dd>
	</dl>
	<p class="text-xs text-slate-500">See repository file <code class="rounded bg-slate-100 px-1">docs/architecture.md</code>.</p>
</main>
