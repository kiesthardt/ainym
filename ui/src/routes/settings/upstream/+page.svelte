<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { Button, Heading, SelectField } from '$lib/ui';
	import type { ActionData, PageData } from './$types';

	let { data, form }: { data: PageData; form: ActionData | undefined } = $props();

	let saving = $state(false);
	let testing = $state(false);

	let provider = $state('');
	let baseUrl = $state('');
	let timeoutSeconds = $state(60);

	const inputClass =
		'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
	const inputMonoClass = `${inputClass} font-mono`;

	$effect(() => {
		if (data.upstream) {
			provider = data.upstream.provider;
			baseUrl = data.upstream.baseUrl;
			timeoutSeconds = data.upstream.timeoutSeconds;
		}
	});
</script>

<main class="mx-auto max-w-xl space-y-6 p-8 font-sans">
	<p class="text-sm text-slate-500 dark:text-slate-400">
		<a href="/" class="text-slate-700 underline dark:text-slate-300">Home</a>
	</p>
	<Heading>Upstream LLM</Heading>
	<p class="text-slate-600 dark:text-slate-400">
		Configure how the Go API reaches your LLM provider (OpenAI, Anthropic, or an OpenAI-compatible base URL).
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
			<SelectField label="Provider" id="provider" name="provider" bind:value={provider}>
				<option value="openai">OpenAI</option>
				<option value="openai_compatible">OpenAI-compatible (custom base URL)</option>
				<option value="anthropic">Anthropic</option>
			</SelectField>

			<div class="space-y-1">
				<label for="baseUrl" class="text-sm font-medium text-slate-800 dark:text-slate-200"
					>Base URL</label
				>
				<input
					id="baseUrl"
					name="baseUrl"
					type="url"
					class={inputMonoClass}
					placeholder="Leave empty for provider default"
					bind:value={baseUrl}
				/>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Required for OpenAI-compatible gateways (LM Studio, Ollama OpenAI API, etc.).
				</p>
			</div>

			<div class="space-y-1">
				<label for="timeoutSeconds" class="text-sm font-medium text-slate-800 dark:text-slate-200"
					>Timeout (seconds)</label
				>
				<input
					id="timeoutSeconds"
					name="timeoutSeconds"
					type="number"
					min="1"
					max="600"
					class={inputClass}
					bind:value={timeoutSeconds}
				/>
			</div>

			<div
				class="space-y-2 rounded border border-slate-100 bg-slate-50 p-3 dark:border-slate-700 dark:bg-slate-800/50"
			>
				<label class="flex items-center gap-2 text-sm text-slate-800 dark:text-slate-200">
					<input type="checkbox" name="updateApiKey" />
					Update API key
				</label>
				<input
					type="password"
					name="apiKey"
					autocomplete="off"
					class={inputMonoClass}
					placeholder={data.upstream.apiKeySet ? 'New key, or leave blank to clear' : 'Optional'}
				/>
				{#if data.upstream.apiKeySet}
					<p class="text-xs text-slate-600 dark:text-slate-400">
						An API key is stored on the server for this process. Check “Update API key” to replace or clear
						it.
					</p>
				{/if}
			</div>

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
