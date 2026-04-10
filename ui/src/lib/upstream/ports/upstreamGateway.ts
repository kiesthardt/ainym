import type { UpstreamDTO, UpstreamPutBody } from '../domain/types';

export interface UpstreamGateway {
	getConfig(): Promise<UpstreamDTO>;
	putConfig(body: UpstreamPutBody): Promise<void>;
	testConnection(): Promise<void>;
}
