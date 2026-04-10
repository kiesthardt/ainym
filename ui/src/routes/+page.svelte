<script lang="ts">
	import { onMount } from 'svelte';
	import { Heading } from '$lib/ui';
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
	<Heading>ainym</Heading>
	<p class="text-slate-600 dark:text-slate-400">
		SvelteKit UI (standalone) talking to the Go API. Dev uses a Vite proxy for <code
			class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-200">/health</code
		>
		and
		<code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-200">/api</code>.
	</p>
	<dl class="space-y-2 text-sm">
		<dt class="font-medium text-slate-800 dark:text-slate-200">Go API (SSR via API_URL)</dt>
		<dd
			class="rounded border border-slate-200 bg-slate-50 p-2 font-mono dark:border-slate-700 dark:bg-slate-900/80"
			>{data.healthFromGoSSR}</dd
		>
		<dt class="font-medium text-slate-800 dark:text-slate-200">Go API (browser)</dt>
		<dd
			class="rounded border border-slate-200 bg-slate-50 p-2 font-mono dark:border-slate-700 dark:bg-slate-900/80"
			>{healthFromBrowser}</dd
		>
	</dl>
	<p class="text-sm">
		<a href="/chat" class="font-medium text-slate-800 underline dark:text-slate-200">Chat pipeline</a>
		— two-stage proxy + external LLM, settings, and audit.
	</p>
	<p class="text-sm">
		<a
			href="/settings/upstream"
			class="font-medium text-slate-800 underline dark:text-slate-200">Upstream LLM settings</a
		>
		— external stage only (same as pipeline external node).
	</p>
	<p class="text-xs text-slate-500 dark:text-slate-400">
		See repository file <code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-200"
			>docs/architecture.md</code
		>.
	</p>
</main>
