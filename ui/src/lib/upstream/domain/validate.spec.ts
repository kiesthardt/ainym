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

	it('requires base URL and model for ners', () => {
		expect(
			validatePutBody({
				provider: 'ners',
				baseUrl: '',
				timeoutSeconds: 30,
				model: 'x/y'
			})
		).toContain('Base URL');
		expect(
			validatePutBody({
				provider: 'ners',
				baseUrl: 'http://127.0.0.1:8000',
				timeoutSeconds: 30,
				model: ''
			})
		).toContain('Model');
		expect(
			validatePutBody({
				provider: 'ners',
				baseUrl: 'http://127.0.0.1:8000',
				timeoutSeconds: 30,
				model: 'dslim/bert-base-NER'
			})
		).toBeNull();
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
