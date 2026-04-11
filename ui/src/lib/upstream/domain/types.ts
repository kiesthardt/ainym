/** Must stay aligned with Go domain.ProviderKind and JSON API. */
export type ProviderKind =
	| 'openai'
	| 'openai_compatible'
	| 'anthropic'
	| 'passthrough'
	| 'ners';

/** GET /api/v1/upstream and GET /api/v1/proxy */
export interface StageDTO {
	provider: ProviderKind;
	baseUrl: string;
	timeoutSeconds: number;
	apiKeySet: boolean;
	systemPrompt: string;
	model?: string;
	/** Only set on GET /proxy — default when stored prompt is empty */
	systemPromptDefault?: string;
}

/** @deprecated alias */
export type UpstreamDTO = StageDTO;

/** Body for PUT /api/v1/upstream or /proxy (apiKey omitted = leave unchanged). */
export interface StagePutBody {
	provider: ProviderKind;
	baseUrl: string;
	timeoutSeconds: number;
	apiKey?: string;
	/** Sent explicitly on save (may be empty string). */
	systemPrompt?: string;
	model?: string;
}

/** @deprecated alias */
export type UpstreamPutBody = StagePutBody;
