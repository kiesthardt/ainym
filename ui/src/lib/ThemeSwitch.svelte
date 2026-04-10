<script lang="ts">
	import { onMount } from 'svelte';
	import Moon from '@lucide/svelte/icons/moon';
	import Sun from '@lucide/svelte/icons/sun';
	import { effectiveTheme, readStoredPreference, setStoredPreference, type ThemePreference } from '$lib/theme';

	let pref = $state<ThemePreference>('system');

	/** Re-read `prefers-color-scheme` when pref is `system` (not reactive otherwise). */
	let colorSchemeEpoch = $state(0);

	const isDark = $derived.by(() => {
		colorSchemeEpoch;
		return effectiveTheme(pref) === 'dark';
	});

	function syncFromStorage() {
		pref = readStoredPreference();
	}

	onMount(() => {
		syncFromStorage();
		const mq = window.matchMedia('(prefers-color-scheme: dark)');
		const onMq = () => {
			colorSchemeEpoch++;
		};
		mq.addEventListener('change', onMq);
		const onTheme = () => {
			syncFromStorage();
			colorSchemeEpoch++;
		};
		window.addEventListener('ainym-theme', onTheme);
		return () => {
			mq.removeEventListener('change', onMq);
			window.removeEventListener('ainym-theme', onTheme);
		};
	});

	function toggle() {
		setStoredPreference(isDark ? 'light' : 'dark');
		pref = readStoredPreference();
	}
</script>

<button
	type="button"
	role="switch"
	aria-checked={isDark}
	aria-label={isDark ? 'Dark mode on' : 'Light mode on'}
	onclick={toggle}
	class="relative h-7 w-12 shrink-0 cursor-pointer rounded-full border border-slate-300/80 p-0.5 transition-colors duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-400 focus-visible:ring-offset-2 focus-visible:ring-offset-white dark:border-slate-500 dark:focus-visible:ring-slate-500 dark:focus-visible:ring-offset-slate-950 {isDark
		? 'bg-slate-700 dark:bg-slate-500'
		: 'bg-slate-200 dark:bg-slate-600'}"
>
	<span
		class="pointer-events-none absolute top-0.5 left-0.5 flex size-6 items-center justify-center rounded-full bg-white shadow-md transition-transform duration-200 ease-out will-change-transform {isDark
			? 'translate-x-5'
			: 'translate-x-0'}"
	>
		{#if isDark}
			<Moon size={14} class="text-slate-800" aria-hidden="true" />
		{:else}
			<Sun size={14} class="text-amber-600" aria-hidden="true" />
		{/if}
	</span>
</button>
