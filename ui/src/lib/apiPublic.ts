import { browser } from '$app/environment';
import { env } from '$env/dynamic/public';

/**
 * Base URL for browser-side API calls when UI and API are on different origins.
 * Empty means same-origin (e.g. reverse proxy or dev proxy for relative paths).
 */
export function apiUrlBrowser(): string {
	if (!browser) return '';
	const raw = env.PUBLIC_API_URL?.trim();
	return raw ? raw.replace(/\/$/, '') : '';
}
