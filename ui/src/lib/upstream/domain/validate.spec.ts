import { describe, expect, it } from 'vitest';
import { validatePutBody } from './validate';
import type { UpstreamPutBody } from './types';

describe('validatePutBody', () => {
	it('rejects unknown provider', () => {
		const b = { provider: 'other', baseUrl: '', timeoutSeconds: 30 } as unknown as UpstreamPutBody;
		expect(validatePutBody(b)).toBeTruthy();
	});

	it('requires base URL for openai_compatible', () => {
		const b: UpstreamPutBody = {
			provider: 'openai_compatible',
			baseUrl: '  ',
			timeoutSeconds: 30
		};
		expect(validatePutBody(b)).toContain('Base URL');
	});

	it('accepts openai with empty base URL', () => {
		const b: UpstreamPutBody = {
			provider: 'openai',
			baseUrl: '',
			timeoutSeconds: 30
		};
		expect(validatePutBody(b)).toBeNull();
	});

	it('accepts passthrough with empty base URL', () => {
		const b: UpstreamPutBody = {
			provider: 'passthrough',
			baseUrl: '',
			timeoutSeconds: 30
		};
		expect(validatePutBody(b)).toBeNull();
	});

	it('rejects bad timeout', () => {
		const b: UpstreamPutBody = {
			provider: 'openai',
			baseUrl: '',
			timeoutSeconds: 0
		};
		expect(validatePutBody(b)).toContain('Timeout');
	});
});
