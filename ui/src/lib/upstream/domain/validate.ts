import type { ProviderKind, StagePutBody } from './types';

const providers: ProviderKind[] = ['openai', 'openai_compatible', 'anthropic', 'passthrough'];

export function normalizePutBody(body: StagePutBody): StagePutBody {
	return {
		provider: body.provider,
		baseUrl: body.baseUrl.trim(),
		timeoutSeconds: body.timeoutSeconds,
		systemPrompt: body.systemPrompt?.trim() ?? '',
		model: body.model?.trim() ?? '',
		...(body.apiKey !== undefined ? { apiKey: body.apiKey } : {})
	};
}

/** Returns a user-visible error message or null if valid. */
export function validatePutBody(body: StagePutBody): string | null {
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
