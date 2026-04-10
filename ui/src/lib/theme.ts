export const THEME_STORAGE_KEY = 'ainym-theme';

export type ThemePreference = 'system' | 'light' | 'dark';

export function parseStoredPreference(raw: string | null): ThemePreference {
	if (raw === 'light' || raw === 'dark' || raw === 'system') return raw;
	return 'system';
}

export function readStoredPreference(): ThemePreference {
	if (typeof localStorage === 'undefined') return 'system';
	return parseStoredPreference(localStorage.getItem(THEME_STORAGE_KEY));
}

export function writeStoredPreference(pref: ThemePreference): void {
	localStorage.setItem(THEME_STORAGE_KEY, pref);
}

export function mediaPrefersDark(): boolean {
	return globalThis.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false;
}

/** Resolved light/dark for display and `.dark` class. */
export function effectiveTheme(pref: ThemePreference): 'light' | 'dark' {
	if (pref === 'system') return mediaPrefersDark() ? 'dark' : 'light';
	return pref;
}

export function applyEffectiveToDocument(pref: ThemePreference): void {
	document.documentElement.classList.toggle('dark', effectiveTheme(pref) === 'dark');
}

/** Persist, update DOM, notify same-tab listeners (storage event does not fire locally). */
export function setStoredPreference(pref: ThemePreference): void {
	writeStoredPreference(pref);
	applyEffectiveToDocument(pref);
	if (typeof window !== 'undefined') {
		window.dispatchEvent(new CustomEvent('ainym-theme'));
	}
}

let mediaQuery: MediaQueryList | null = null;

function onSystemThemeChange(): void {
	if (readStoredPreference() === 'system') {
		applyEffectiveToDocument('system');
		window.dispatchEvent(new CustomEvent('ainym-theme'));
	}
}

/** Call once in the browser (e.g. layout onMount). Returns cleanup. */
export function initClientTheme(): () => void {
	applyEffectiveToDocument(readStoredPreference());

	const onStorage = (e: StorageEvent) => {
		if (e.key === THEME_STORAGE_KEY || e.key === null) {
			applyEffectiveToDocument(readStoredPreference());
			window.dispatchEvent(new CustomEvent('ainym-theme'));
		}
	};
	window.addEventListener('storage', onStorage);

	mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
	mediaQuery.addEventListener('change', onSystemThemeChange);

	return () => {
		window.removeEventListener('storage', onStorage);
		mediaQuery?.removeEventListener('change', onSystemThemeChange);
		mediaQuery = null;
	};
}
