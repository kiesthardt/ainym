import { normalizePutBody, validatePutBody } from '../domain/validate';
import type { UpstreamPutBody } from '../domain/types';
import type { UpstreamGateway } from '../ports/upstreamGateway';

export async function saveUpstreamSettings(
	gateway: UpstreamGateway,
	body: UpstreamPutBody
): Promise<{ ok: true } | { ok: false; error: string }> {
	const normalized = normalizePutBody(body);
	const err = validatePutBody(normalized);
	if (err) {
		return { ok: false, error: err };
	}
	try {
		await gateway.putConfig(normalized);
		return { ok: true };
	} catch (e) {
		const msg = e instanceof Error ? e.message : String(e);
		return { ok: false, error: msg };
	}
}

export async function runConnectionTest(
	gateway: UpstreamGateway
): Promise<{ ok: true } | { ok: false; error: string }> {
	try {
		await gateway.testConnection();
		return { ok: true };
	} catch (e) {
		const msg = e instanceof Error ? e.message : String(e);
		return { ok: false, error: msg };
	}
}
