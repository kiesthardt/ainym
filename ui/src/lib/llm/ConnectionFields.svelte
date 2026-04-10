<script lang="ts">
	import { SelectField } from '$lib/ui';

	let {
		provider = $bindable(''),
		baseUrl = $bindable(''),
		timeoutSeconds = $bindable(60),
		idPrefix = ''
	}: {
		provider?: string;
		baseUrl?: string;
		timeoutSeconds?: number;
		idPrefix?: string;
	} = $props();

	const inputClass =
		'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
	const inputMonoClass = `${inputClass} font-mono`;
</script>

<SelectField label="Provider" id={`${idPrefix}provider`} name="provider" bind:value={provider}>
	<option value="openai">OpenAI</option>
	<option value="openai_compatible">OpenAI-compatible (custom base URL)</option>
	<option value="anthropic">Anthropic</option>
	<option value="passthrough">Passthrough (echo prompt as reply)</option>
</SelectField>

<div class="space-y-1">
	<label for={`${idPrefix}baseUrl`} class="text-sm font-medium text-slate-800 dark:text-slate-200"
		>Base URL</label
	>
	<input
		id={`${idPrefix}baseUrl`}
		name="baseUrl"
		type="url"
		class={inputMonoClass}
		placeholder="Leave empty for provider default (not used for passthrough)"
		bind:value={baseUrl}
	/>
	<p class="text-xs text-slate-500 dark:text-slate-400">
		Required for OpenAI-compatible gateways. Ignored for passthrough unless you set a URL for your own
		notes.
	</p>
</div>

<div class="space-y-1">
	<label for={`${idPrefix}timeoutSeconds`} class="text-sm font-medium text-slate-800 dark:text-slate-200"
		>Timeout (seconds)</label
	>
	<input
		id={`${idPrefix}timeoutSeconds`}
		name="timeoutSeconds"
		type="number"
		min="1"
		max="600"
		class={inputClass}
		bind:value={timeoutSeconds}
	/>
</div>
