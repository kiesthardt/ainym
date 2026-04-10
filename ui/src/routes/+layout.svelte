<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { locales, localizeHref } from '$lib/paraglide/runtime';
	import favicon from '$lib/assets/favicon.svg';
	import ThemeSwitch from '$lib/ThemeSwitch.svelte';
	import { initClientTheme } from '$lib/theme';
	import './layout.css';

	let { children } = $props();

	onMount(() => initClientTheme());
</script>

<svelte:head><link rel="icon" href={favicon} /></svelte:head>

<div
	class="min-h-screen bg-white text-slate-900 antialiased dark:bg-slate-950 dark:text-slate-100"
>
	<header
		class="flex justify-end border-b border-slate-200 px-4 py-3 dark:border-slate-800"
	>
		<ThemeSwitch />
	</header>
	{@render children()}
</div>

<div style="display:none">
	{#each locales as locale}
		<a href={localizeHref(page.url.pathname, { locale })}>{locale}</a>
	{/each}
</div>
