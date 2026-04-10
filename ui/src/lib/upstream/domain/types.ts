/** Must stay aligned with Go domain.ProviderKind and JSON API. */
export type ProviderKind = 'openai' | 'openai_compatible' | 'anthropic';

/** GET /api/v1/upstream */
export interface UpstreamDTO {
	provider: ProviderKind;
	baseUrl: string;
	timeoutSeconds: number;
	apiKeySet: boolean;
}

/** Body for PUT /api/v1/upstream (apiKey omitted = leave unchanged). */
export interface UpstreamPutBody {
	provider: ProviderKind;
	baseUrl: string;
	timeoutSeconds: number;
	apiKey?: string;
}
