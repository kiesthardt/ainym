export type ChatTurn = { role: string; content: string };

export type ChatResponse = {
	proxyOutput: string;
	content: string;
};

export type AuditEntry = {
	id: string;
	stage: string;
	timestamp: string;
	request: unknown;
	response: unknown;
	error?: string;
};

function apiRoot(apiBase: string): string {
	return apiBase.replace(/\/$/, '');
}

/** POST /api/v1/chat — apiBase '' uses same-origin paths. */
export async function postChat(apiBase: string, messages: ChatTurn[]): Promise<ChatResponse> {
	const root = apiRoot(apiBase);
	const url = `${root}/api/v1/chat`;
	const r = await fetch(url, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ messages })
	});
	if (!r.ok) {
		let msg = `HTTP ${r.status}`;
		try {
			const j = (await r.json()) as { error?: string };
			if (j.error) msg = j.error;
		} catch {
			/* ignore */
		}
		throw new Error(msg);
	}
	return (await r.json()) as ChatResponse;
}

/** GET /api/v1/audit */
export async function fetchAudit(
	apiBase: string,
	stage: 'proxy' | 'external' | 'all',
	limit: number
): Promise<AuditEntry[]> {
	const root = apiRoot(apiBase);
	const qs = new URLSearchParams({ stage, limit: String(limit) });
	const url = `${root}/api/v1/audit?${qs}`;
	const r = await fetch(url);
	if (!r.ok) {
		throw new Error(`audit HTTP ${r.status}`);
	}
	const j = (await r.json()) as { entries?: AuditEntry[] };
	return j.entries ?? [];
}
