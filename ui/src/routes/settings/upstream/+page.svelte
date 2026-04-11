<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import ApiKeyFieldset from '$lib/llm/ApiKeyFieldset.svelte';
	import ConnectionFields from '$lib/llm/ConnectionFields.svelte';
	import { Button, Heading } from '$lib/ui';
	import type { ActionData, PageData } from './$types';

	let { data, form }: { data: PageData; form: ActionData | undefined } = $props();

	let saving = $state(false);
	let testing = $state(false);

	let provider = $state('');
	let baseUrl = $state('');
	let timeoutSeconds = $state(60);
	let systemPrompt = $state('');
	let model = $state('');

	const inputClass =
		'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';

	const showApiKey = $derived(provider !== 'ners' && provider !== 'passthrough');
	const modelPlaceholder = $derived(
		provider === 'ners' ? 'Hugging Face model id (required)' : 'Leave empty for provider default (e.g. gpt-4o-mini, Claude 3.5 Sonnet)'
	);

	$effect(() => {
		if (data.upstream) {
			provider = data.upstream.provider;
			baseUrl = data.upstream.baseUrl;
			timeoutSeconds = data.upstream.timeoutSeconds;
			systemPrompt = data.upstream.systemPrompt ?? '';
			model = data.upstream.model ?? '';
		}
	});
</script>

<main class="mx-auto max-w-xl space-y-6 p-8 font-sans">
	<p class="text-sm text-slate-500 dark:text-slate-400">
		<a href="/" class="text-slate-700 underline dark:text-slate-300">Home</a>
		·
		<a href="/chat" class="text-slate-700 underline dark:text-slate-300">Chat pipeline</a>
	</p>
	<Heading>Upstream LLM</Heading>
	<p class="text-slate-600 dark:text-slate-400">
		Configure how the Go API reaches the external stage: OpenAI, Anthropic, OpenAI-compatible URL,
		NERS anonymization service, or passthrough for testing.
	</p>

	{#if data.loadError}
		<p
			class="rounded border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900 dark:border-amber-800 dark:bg-amber-950/50 dark:text-amber-200"
		>
			Could not load settings: {data.loadError}
		</p>
	{/if}

	{#if data.upstream}
		<form
			method="POST"
			action="?/save"
			class="space-y-4 rounded border border-slate-200 bg-white p-4 shadow-sm dark:border-slate-700 dark:bg-slate-900"
			use:enhance={() => {
				saving = true;
				return async ({ result, update }) => {
					await update();
					saving = false;
					if (result.type === 'success') {
						await invalidateAll();
					}
				};
			}}
		>
			<ConnectionFields bind:provider bind:baseUrl bind:timeoutSeconds />

			<div class="space-y-1">
				<label for="model" class="text-sm font-medium text-slate-800 dark:text-slate-200">Model</label>
				<input
					id="model"
					name="model"
					type="text"
					class={inputClass}
					placeholder={modelPlaceholder}
					bind:value={model}
				/>
			</div>

			<div class="space-y-1">
				<label for="systemPrompt" class="text-sm font-medium text-slate-800 dark:text-slate-200"
					>System prompt</label
				>
				<textarea
					id="systemPrompt"
					name="systemPrompt"
					rows="5"
					class={inputClass}
					placeholder="Optional instructions for the external model (applied to the sanitized message step)."
					bind:value={systemPrompt}
				></textarea>
			</div>

			{#if showApiKey}
				<ApiKeyFieldset apiKeySet={data.upstream.apiKeySet} />
			{/if}

			{#if form && 'error' in form && form.error}
				<p class="text-sm text-red-600 dark:text-red-400">{form.error}</p>
			{/if}
			{#if form && 'success' in form && form.success}
				<p class="text-sm text-green-700 dark:text-green-400">Saved.</p>
			{/if}

			<Button type="submit" disabled={saving}>
				{saving ? 'Saving…' : 'Save'}
			</Button>
		</form>

		<form
			method="POST"
			action="?/test"
			class="flex flex-wrap items-center gap-3"
			use:enhance={() => {
				testing = true;
				return async ({ result, update }) => {
					await update();
					testing = false;
				};
			}}
		>
			<Button type="submit" variant="secondary" disabled={testing}>
				{testing ? 'Testing…' : 'Test connection'}
			</Button>
			{#if form && 'testOk' in form && form.testOk}
				<span class="text-sm text-green-700 dark:text-green-400">Connection OK</span>
			{/if}
			{#if form && 'testError' in form && form.testError}
				<span class="text-sm text-red-600 dark:text-red-400">{form.testError}</span>
			{/if}
		</form>
	{/if}
</main>
