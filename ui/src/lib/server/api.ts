/**
 * Base URL for server-side requests to planner (SvelteKit load, hooks, actions).
 * In Docker dev: http://planner:8080. On host: http://127.0.0.1:8080.
 */
export function apiUrlServer(): string {
	const raw = process.env.API_URL?.trim();
	if (raw) return raw.replace(/\/$/, '');
	return 'http://localhost:8080';
}
