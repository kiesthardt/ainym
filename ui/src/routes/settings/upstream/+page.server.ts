import { fail } from '@sveltejs/kit';
import { apiUrlServer } from '$lib/server/api';
import { createFetchUpstreamGateway } from '$lib/upstream/adapters/fetchUpstreamGateway';
import { runConnectionTest, saveUpstreamSettings } from '$lib/upstream/app/upstreamSettings';
import type { ProviderKind, UpstreamPutBody } from '$lib/upstream/domain/types';
import type { Actions, PageServerLoad } from './$types';

function gw() {
	return createFetchUpstreamGateway(apiUrlServer());
}

export const load: PageServerLoad = async () => {
	try {
		const upstream = await gw().getConfig();
		return { upstream, loadError: null as string | null };
	} catch (e) {
		return {
			upstream: null,
			loadError: e instanceof Error ? e.message : String(e)
		};
	}
};

export const actions = {
	save: async ({ request }) => {
		const fd = await request.formData();
		const provider = String(fd.get('provider') ?? '');
		const baseUrl = String(fd.get('baseUrl') ?? '');
		const timeoutSeconds = Number(fd.get('timeoutSeconds') ?? 0);
		const updateApiKey = fd.get('updateApiKey') === 'on';
		const apiKeyRaw = fd.get('apiKey');
		const apiKeyStr = apiKeyRaw != null && String(apiKeyRaw) !== '' ? String(apiKeyRaw) : '';

		const body: UpstreamPutBody = {
			provider: provider as ProviderKind,
			baseUrl,
			timeoutSeconds
		};
		if (updateApiKey) {
			body.apiKey = apiKeyStr;
		}

		const result = await saveUpstreamSettings(gw(), body);
		if (!result.ok) {
			return fail(400, { error: result.error });
		}
		return { success: true as const };
	},

	test: async () => {
		const result = await runConnectionTest(gw());
		if (!result.ok) {
			return fail(502, { testError: result.error });
		}
		return { testOk: true as const };
	}
} satisfies Actions;
