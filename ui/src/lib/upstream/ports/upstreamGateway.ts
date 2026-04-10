import type { StageDTO, StagePutBody } from '../domain/types';

export interface UpstreamGateway {
	getConfig(): Promise<StageDTO>;
	putConfig(body: StagePutBody): Promise<void>;
	testConnection(): Promise<void>;
}
