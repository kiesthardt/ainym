<script lang="ts">
	import ConnectionFields from '$lib/llm/ConnectionFields.svelte';
	import { saveUpstreamSettings } from '$lib/upstream/app/upstreamSettings';
	import type { StagePutBody } from '$lib/upstream/domain/types';
	import type { UpstreamGateway } from '$lib/upstream/ports/upstreamGateway';

	let {
		gateway,
		title,
		prefillPromptFromDefault = false,
		idPrefix = 'panel-',
		onClose
	}: {
		gateway: UpstreamGateway;
		title: string;
		prefillPromptFromDefault?: boolean;
		idPrefix?: string;
		onClose?: () => void;
	} = $props();

	let provider = $state('');
	let baseUrl = $state('');
	let timeoutSeconds = $state(60);
	let systemPrompt = $state('');
	let model = $state('');
	let apiKeySet = $state(false);
	let updateApiKey = $state(false);
	let apiKeyValue = $state('');

	let loadError = $state('');
	let saveError = $state('');
	let saveOk = $state(false);
	let testing = $state(false);
	let testMsg = $state('');
	let saving = $state(false);

	const inputClass =
		'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';

	const btnPrimary =
		'rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-50 dark:bg-slate-100 dark:text-slate-900';
	const btnSecondary =
		'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-800 disabled:opacity-50 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';

	const showApiKey = $derived(provider !== 'ners' && provider !== 'passthrough');
	const modelPlaceholder = $derived(
		provider === 'ners' ? 'Hugging Face model id (required)' : 'Empty = provider default'
	);

	async function load() {
		loadError = '';
		try {
			const c = await gateway.getConfig();
			provider = c.provider;
			baseUrl = c.baseUrl;
			timeoutSeconds = c.timeoutSeconds;
			apiKeySet = c.apiKeySet;
			updateApiKey = false;
			apiKeyValue = '';
			if (prefillPromptFromDefault && !c.systemPrompt && c.systemPromptDefault) {
				systemPrompt = c.systemPromptDefault;
			} else {
				systemPrompt = c.systemPrompt ?? '';
			}
			model = c.model ?? '';
		} catch (e) {
			loadError = e instanceof Error ? e.message : String(e);
		}
	}

	$effect(() => {
		void gateway;
		void load();
	});

	async function save() {
		saveError = '';
		saveOk = false;
		saving = true;
		const body: StagePutBody = {
			provider: provider as StagePutBody['provider'],
			baseUrl,
			timeoutSeconds,
			systemPrompt,
			model
		};
		if (updateApiKey) {
			body.apiKey = apiKeyValue;
		}
		const res = await saveUpstreamSettings(gateway, body);
		saving = false;
		if (!res.ok) {
			saveError = res.error;
			return;
		}
		saveOk = true;
		await load();
	}

	async function testConn() {
		testMsg = '';
		testing = true;
		try {
			await gateway.testConnection();
			testMsg = 'ok';
		} catch (e) {
			testMsg = e instanceof Error ? e.message : String(e);
		}
		testing = false;
	}
</script>

<div
	class="space-y-4 rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-700 dark:bg-slate-900/80"
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h2 class="text-lg font-semibold text-slate-900 dark:text-slate-100">{title}</h2>
		{#if onClose}
			<button
				type="button"
				class="text-sm text-slate-600 underline dark:text-slate-400"
				onclick={() => onClose?.()}>Close</button
			>
		{/if}
	</div>

	{#if loadError}
		<p class="text-sm text-red-600 dark:text-red-400">{loadError}</p>
	{:else}
		<ConnectionFields bind:provider bind:baseUrl bind:timeoutSeconds {idPrefix} />

		<div class="space-y-1">
			<label for={`${idPrefix}model`} class="text-sm font-medium text-slate-800 dark:text-slate-200"
				>Model</label
			>
			<input
				id={`${idPrefix}model`}
				type="text"
				class={inputClass}
				placeholder={modelPlaceholder}
				bind:value={model}
			/>
		</div>

		<div class="space-y-1">
			<label
				for={`${idPrefix}systemPrompt`}
				class="text-sm font-medium text-slate-800 dark:text-slate-200">System prompt</label
			>
			<textarea
				id={`${idPrefix}systemPrompt`}
				rows="6"
				class={inputClass}
				placeholder={prefillPromptFromDefault
					? 'Empty = server default redaction instructions'
					: 'Optional instructions for this stage'}
				bind:value={systemPrompt}
			></textarea>
		</div>

		{#if showApiKey}
			<div
				class="space-y-2 rounded border border-slate-100 bg-white p-3 dark:border-slate-700 dark:bg-slate-950/50"
			>
				<label class="flex items-center gap-2 text-sm text-slate-800 dark:text-slate-200">
					<input type="checkbox" bind:checked={updateApiKey} />
					Update API key
				</label>
				<input
					type="password"
					autocomplete="off"
					class="{inputClass} font-mono"
					placeholder={apiKeySet ? 'New key, or leave blank to clear' : 'Optional'}
					bind:value={apiKeyValue}
				/>
				{#if apiKeySet}
					<p class="text-xs text-slate-600 dark:text-slate-400">
						Check “Update API key” to replace or clear the stored key.
					</p>
				{/if}
			</div>
		{/if}

		{#if saveError}
			<p class="text-sm text-red-600 dark:text-red-400">{saveError}</p>
		{/if}
		{#if saveOk}
			<p class="text-sm text-green-700 dark:text-green-400">Saved.</p>
		{/if}

		<div class="flex flex-wrap gap-2">
			<button type="button" class={btnPrimary} disabled={saving} onclick={() => void save()}>
				{saving ? 'Saving…' : 'Save'}
			</button>
			<button type="button" class={btnSecondary} disabled={testing} onclick={() => void testConn()}>
				{testing ? 'Testing…' : 'Test connection'}
			</button>
		</div>
		{#if testMsg}
			<p
				class="text-sm {testMsg === 'ok'
					? 'text-green-700 dark:text-green-400'
					: 'text-red-600 dark:text-red-400'}"
			>
				{testMsg === 'ok' ? 'Connection OK' : testMsg}
			</p>
		{/if}
	{/if}
</div>
