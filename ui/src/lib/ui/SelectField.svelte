<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		label,
		id,
		name,
		value = $bindable(''),
		hint,
		class: clazz = '',
		children
	}: {
		label: string;
		id: string;
		name: string;
		value?: string;
		hint?: string;
		class?: string;
		children: Snippet;
	} = $props();

	const fieldClass =
		'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100 ' +
		clazz;
</script>

<div class="space-y-1">
	<label for={id} class="text-sm font-medium text-slate-800 dark:text-slate-200">{label}</label>
	<select {id} {name} class={fieldClass} bind:value>{@render children()}</select>
	{#if hint}
		<p class="text-xs text-slate-500 dark:text-slate-400">{hint}</p>
	{/if}
</div>
