<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		variant = 'primary',
		type = 'button',
		disabled = false,
		class: clazz = '',
		onclick,
		children
	}: {
		variant?: 'primary' | 'secondary';
		type?: 'button' | 'submit' | 'reset';
		disabled?: boolean;
		class?: string;
		onclick?: (e: MouseEvent) => void | Promise<void>;
		children: Snippet;
	} = $props();

	const variantClass =
		variant === 'primary'
			? 'rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-50 dark:bg-slate-100 dark:text-slate-900'
			: 'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-800 disabled:opacity-50 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
</script>

<button {type} {disabled} class="{variantClass} {clazz}" {onclick}>{@render children()}</button>
