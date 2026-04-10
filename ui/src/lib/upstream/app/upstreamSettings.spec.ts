import { describe, expect, it, vi } from 'vitest';
import { saveUpstreamSettings } from './upstreamSettings';
import type { UpstreamGateway } from '../ports/upstreamGateway';
import type { UpstreamDTO } from '../domain/types';

describe('saveUpstreamSettings', () => {
	it('does not call gateway when validation fails', async () => {
		const putConfig = vi.fn();
		const gateway: UpstreamGateway = {
			getConfig: vi.fn(),
			putConfig,
			testConnection: vi.fn()
		};
		const res = await saveUpstreamSettings(gateway, {
			provider: 'openai_compatible',
			baseUrl: '',
			timeoutSeconds: 30
		});
		expect(res.ok).toBe(false);
		expect(putConfig).not.toHaveBeenCalled();
	});

	it('calls gateway when valid', async () => {
		const putConfig = vi.fn().mockResolvedValue(undefined);
		const gateway: UpstreamGateway = {
			getConfig: vi.fn(async (): Promise<UpstreamDTO> => ({
				provider: 'openai',
				baseUrl: 'https://api.openai.com/v1',
				timeoutSeconds: 60,
				apiKeySet: false,
				systemPrompt: '',
				model: ''
			})),
			putConfig,
			testConnection: vi.fn()
		};
		const res = await saveUpstreamSettings(gateway, {
			provider: 'openai',
			baseUrl: '',
			timeoutSeconds: 30
		});
		expect(res.ok).toBe(true);
		expect(putConfig).toHaveBeenCalledOnce();
	});
});
