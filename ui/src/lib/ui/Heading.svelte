<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		level = 1,
		class: clazz = '',
		children
	}: {
		level?: 1 | 2 | 3;
		class?: string;
		children: Snippet;
	} = $props();

	const tag = $derived(level === 1 ? 'h1' : level === 2 ? 'h2' : 'h3');
	const base = $derived(
		'font-semibold text-slate-900 dark:text-slate-100 ' +
			(level === 1 ? 'text-2xl' : level === 2 ? 'text-xl' : 'text-lg')
	);
</script>

<svelte:element this={tag} class="{base} {clazz}">{@render children()}</svelte:element>
