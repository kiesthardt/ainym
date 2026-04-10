<script lang="ts">
	import { onMount } from 'svelte';
	import { apiUrlBrowser } from '$lib/apiPublic';
	import StagePanel from '$lib/pipeline/StagePanel.svelte';
	import { fetchAudit, postChat, type AuditEntry, type ChatTurn } from '$lib/pipeline/chatApi';
	import { createFetchProxyGateway } from '$lib/upstream/adapters/fetchProxyGateway';
	import { createFetchUpstreamGateway } from '$lib/upstream/adapters/fetchUpstreamGateway';
	import { Button, Heading } from '$lib/ui';

	const apiBase = $derived(apiUrlBrowser().replace(/\/$/, ''));
	const proxyGw = $derived(createFetchProxyGateway(apiBase));
	const extGw = $derived(createFetchUpstreamGateway(apiBase));

	let panel = $state<null | 'proxy' | 'external'>(null);
	let messages = $state<ChatTurn[]>([]);
	let input = $state('');
	let busy = $state(false);
	let err = $state('');
	let lastProxyOut = $state('');
	let proxyAudit = $state<AuditEntry[]>([]);
	let extAudit = $state<AuditEntry[]>([]);

	async function refreshAudit() {
		try {
			const [p, e] = await Promise.all([
				fetchAudit(apiBase, 'proxy', 20),
				fetchAudit(apiBase, 'external', 20)
			]);
			proxyAudit = p;
			extAudit = e;
		} catch {
			/* ignore */
		}
	}

	onMount(() => {
		void refreshAudit();
	});

	function fmtJson(v: unknown): string {
		try {
			return JSON.stringify(v, null, 2);
		} catch {
			return String(v);
		}
	}

	async function send() {
		const t = input.trim();
		if (!t || busy) return;
		input = '';
		err = '';
		busy = true;
		const next: ChatTurn[] = [...messages, { role: 'user', content: t }];
		messages = next;
		try {
			const out = await postChat(apiBase, next);
			lastProxyOut = out.proxyOutput;
			messages = [...next, { role: 'assistant', content: out.content }];
			await refreshAudit();
		} catch (e) {
			err = e instanceof Error ? e.message : String(e);
			messages = next.slice(0, -1);
			input = t;
		}
		busy = false;
	}

	function nodeClass(active: boolean): string {
		const base =
			'rounded-lg border px-4 py-3 text-left text-sm font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-slate-400';
		return active
			? `${base} border-slate-900 bg-slate-900 text-white dark:border-slate-100 dark:bg-slate-100 dark:text-slate-900`
			: `${base} border-slate-200 bg-white text-slate-800 hover:border-slate-400 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100`;
	}
</script>

<main class="mx-auto max-w-4xl space-y-6 p-6 font-sans">
	<p class="text-sm text-slate-500 dark:text-slate-400">
		<a href="/" class="text-slate-700 underline dark:text-slate-300">Home</a>
		·
		<a href="/settings/upstream" class="text-slate-700 underline dark:text-slate-300">Upstream only</a>
	</p>

	<Heading>Chat pipeline</Heading>
	<p class="text-sm text-slate-600 dark:text-slate-400">
		Messages go through the <strong>proxy</strong> model first (redaction / placeholders), then the
		<strong>external</strong> model. Click a stage to edit connection, model, and system prompt. Use
		<strong>passthrough</strong> on either stage to echo the prompt for testing.
	</p>

	<div class="flex flex-wrap items-center gap-3">
		<button
			type="button"
			class={nodeClass(panel === 'proxy')}
			onclick={() => (panel = panel === 'proxy' ? null : 'proxy')}
		>
			Proxy LLM
		</button>
		<span class="text-slate-400" aria-hidden="true">→</span>
		<button
			type="button"
			class={nodeClass(panel === 'external')}
			onclick={() => (panel = panel === 'external' ? null : 'external')}
		>
			External LLM
		</button>
	</div>

	{#if panel === 'proxy'}
		<StagePanel
			gateway={proxyGw}
			title="Proxy LLM"
			prefillPromptFromDefault={true}
			idPrefix="proxy-"
			onClose={() => (panel = null)}
		/>
	{:else if panel === 'external'}
		<StagePanel gateway={extGw} title="External LLM" idPrefix="ext-" onClose={() => (panel = null)} />
	{/if}

	<section class="space-y-3 rounded-lg border border-slate-200 bg-white p-4 dark:border-slate-700 dark:bg-slate-900">
		<h2 class="text-sm font-semibold text-slate-800 dark:text-slate-200">Conversation</h2>
		<div class="max-h-80 space-y-3 overflow-y-auto rounded border border-slate-100 bg-slate-50 p-3 dark:border-slate-800 dark:bg-slate-950/50">
			{#if messages.length === 0}
				<p class="text-sm text-slate-500 dark:text-slate-400">Send a message to run the pipeline.</p>
			{/if}
			{#each messages as m}
				<div
					class="rounded-md px-3 py-2 text-sm {m.role === 'user'
						? 'ml-8 bg-slate-200 text-slate-900 dark:bg-slate-800 dark:text-slate-100'
						: 'mr-8 bg-white text-slate-800 ring-1 ring-slate-200 dark:bg-slate-900 dark:text-slate-100 dark:ring-slate-700'}"
				>
					<span class="text-xs font-medium uppercase text-slate-500 dark:text-slate-400"
						>{m.role}</span
					>
					<p class="mt-1 whitespace-pre-wrap">{m.content}</p>
				</div>
			{/each}
		</div>
		{#if lastProxyOut && messages.length > 0}
			<p class="text-xs text-slate-500 dark:text-slate-400">
				Last proxy output (sanitized text sent to external):{' '}
				<span class="font-mono text-slate-700 dark:text-slate-300">{lastProxyOut}</span>
			</p>
		{/if}
		{#if err}
			<p class="text-sm text-red-600 dark:text-red-400">{err}</p>
		{/if}
		<div class="flex gap-2">
			<input
				type="text"
				class="min-w-0 flex-1 rounded border border-slate-300 bg-white px-3 py-2 text-sm dark:border-slate-600 dark:bg-slate-900"
				placeholder="Message…"
				bind:value={input}
				disabled={busy}
				onkeydown={(e) => {
					if (e.key === 'Enter' && !e.shiftKey) {
						e.preventDefault();
						void send();
					}
				}}
			/>
			<Button type="button" disabled={busy || !input.trim()} onclick={() => void send()}>Send</Button>
		</div>
	</section>

	<section class="space-y-4">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<h2 class="text-sm font-semibold text-slate-800 dark:text-slate-200">Audit log</h2>
			<button
				type="button"
				class="text-sm text-slate-600 underline dark:text-slate-400"
				onclick={() => void refreshAudit()}>Refresh</button
			>
		</div>
		<div class="grid gap-4 md:grid-cols-2">
			<div class="space-y-2">
				<h3 class="text-xs font-semibold uppercase text-slate-500 dark:text-slate-400">Proxy</h3>
				<ul class="space-y-2 text-xs">
					{#each [...proxyAudit].reverse() as e}
						<li class="rounded border border-slate-200 bg-slate-50 p-2 dark:border-slate-700 dark:bg-slate-900/60">
							<p class="font-mono text-slate-600 dark:text-slate-400">{e.timestamp}</p>
							{#if e.error}
								<p class="text-red-600 dark:text-red-400">{e.error}</p>
							{/if}
							<details class="mt-1">
								<summary class="cursor-pointer text-slate-700 dark:text-slate-300">Request</summary>
								<pre class="mt-1 max-h-40 overflow-auto rounded bg-white p-2 text-[10px] dark:bg-slate-950">{fmtJson(
										e.request
									)}</pre>
							</details>
							<details class="mt-1">
								<summary class="cursor-pointer text-slate-700 dark:text-slate-300">Response</summary>
								<pre class="mt-1 max-h-40 overflow-auto rounded bg-white p-2 text-[10px] dark:bg-slate-950">{fmtJson(
										e.response
									)}</pre>
							</details>
						</li>
					{/each}
				</ul>
			</div>
			<div class="space-y-2">
				<h3 class="text-xs font-semibold uppercase text-slate-500 dark:text-slate-400">External</h3>
				<ul class="space-y-2 text-xs">
					{#each [...extAudit].reverse() as e}
						<li class="rounded border border-slate-200 bg-slate-50 p-2 dark:border-slate-700 dark:bg-slate-900/60">
							<p class="font-mono text-slate-600 dark:text-slate-400">{e.timestamp}</p>
							{#if e.error}
								<p class="text-red-600 dark:text-red-400">{e.error}</p>
							{/if}
							<details class="mt-1">
								<summary class="cursor-pointer text-slate-700 dark:text-slate-300">Request</summary>
								<pre class="mt-1 max-h-40 overflow-auto rounded bg-white p-2 text-[10px] dark:bg-slate-950">{fmtJson(
										e.request
									)}</pre>
							</details>
							<details class="mt-1">
								<summary class="cursor-pointer text-slate-700 dark:text-slate-300">Response</summary>
								<pre class="mt-1 max-h-40 overflow-auto rounded bg-white p-2 text-[10px] dark:bg-slate-950">{fmtJson(
										e.response
									)}</pre>
							</details>
						</li>
					{/each}
				</ul>
			</div>
		</div>
	</section>
</main>
