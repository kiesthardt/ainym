<script lang="ts">
	let {
		apiKeySet = false,
		idPrefix = ''
	}: {
		apiKeySet?: boolean;
		idPrefix?: string;
	} = $props();

	const inputClass =
		'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
	const inputMonoClass = `${inputClass} font-mono`;
</script>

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
		id={`${idPrefix}apiKey`}
		autocomplete="off"
		class={inputMonoClass}
		placeholder={apiKeySet ? 'New key, or leave blank to clear' : 'Optional'}
	/>
	{#if apiKeySet}
		<p class="text-xs text-slate-600 dark:text-slate-400">
			An API key is stored on the server for this process. Check “Update API key” to replace or clear it.
		</p>
	{/if}
</div>
