import type { StageDTO, StagePutBody } from '../domain/types';
import type { UpstreamGateway } from '../ports/upstreamGateway';

/** apiBase: origin only, e.g. http://127.0.0.1:8080 (no trailing slash). */
export function createFetchUpstreamGateway(apiBase: string): UpstreamGateway {
	const base = apiBase.replace(/\/$/, '');

	return {
		async getConfig(): Promise<StageDTO> {
			const r = await fetch(`${base}/api/v1/upstream`);
			if (!r.ok) {
				throw new Error(`GET upstream failed: HTTP ${r.status}`);
			}
			return (await r.json()) as StageDTO;
		},

		async putConfig(body: StagePutBody): Promise<void> {
			const payload: Record<string, unknown> = {
				provider: body.provider,
				baseUrl: body.baseUrl,
				timeoutSeconds: body.timeoutSeconds,
				systemPrompt: body.systemPrompt ?? '',
				model: body.model ?? ''
			};
			if (body.apiKey !== undefined) {
				payload.apiKey = body.apiKey;
			}
			const r = await fetch(`${base}/api/v1/upstream`, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!r.ok) {
				let msg = `HTTP ${r.status}`;
				try {
					const j = (await r.json()) as { error?: string };
					if (j.error) msg = j.error;
				} catch {
					/* ignore */
				}
				throw new Error(msg);
			}
		},

		async testConnection(): Promise<void> {
			const r = await fetch(`${base}/api/v1/upstream/test`, { method: 'POST' });
			if (!r.ok) {
				let msg = `HTTP ${r.status}`;
				try {
					const j = (await r.json()) as { error?: string };
					if (j.error) msg = j.error;
				} catch {
					/* ignore */
				}
				throw new Error(msg);
			}
		}
	};
}
