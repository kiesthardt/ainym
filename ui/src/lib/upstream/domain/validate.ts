import type { ProviderKind, UpstreamPutBody } from './types';

const providers: ProviderKind[] = ['openai', 'openai_compatible', 'anthropic'];

export function normalizePutBody(body: UpstreamPutBody): UpstreamPutBody {
	return {
		provider: body.provider,
		baseUrl: body.baseUrl.trim(),
		timeoutSeconds: body.timeoutSeconds,
		...(body.apiKey !== undefined ? { apiKey: body.apiKey } : {})
	};
}

/** Returns a user-visible error message or null if valid. */
export function validatePutBody(body: UpstreamPutBody): string | null {
	if (!providers.includes(body.provider)) {
		return 'Invalid provider.';
	}
	if (body.provider === 'openai_compatible' && body.baseUrl.trim() === '') {
		return 'Base URL is required for OpenAI-compatible providers.';
	}
	if (body.baseUrl.trim() !== '') {
		try {
			const u = new URL(body.baseUrl.trim());
			if (u.protocol !== 'http:' && u.protocol !== 'https:') {
				return 'Base URL must use http or https.';
			}
		} catch {
			return 'Invalid base URL.';
		}
	}
	if (body.timeoutSeconds < 1 || body.timeoutSeconds > 600) {
		return 'Timeout must be between 1 and 600 seconds.';
	}
	return null;
}
