import { apiUrlServer } from '$lib/server/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async () => {
	const base = apiUrlServer();
	const res = await fetch(`${base}/health`);
	const body = await res.text();
	let healthLabel = body;
	try {
		const j = JSON.parse(body) as { status?: string };
		if (j?.status) healthLabel = j.status;
	} catch {
		// keep raw body
	}
	return {
		healthFromGoSSR: res.ok ? healthLabel : `error ${res.status}: ${body}`
	};
};
