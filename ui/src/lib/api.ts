// Talks to the SpareRoom server. Every change sends the X-SpareRoom header,
// which the server requires so other websites can't make changes here.
import { goto } from '$app/navigation';

export class ApiError extends Error {
	constructor(
		message: string,
		public status: number
	) {
		super(message);
	}
}

export async function api<T = Record<string, unknown>>(
	method: 'GET' | 'POST',
	path: string,
	body?: unknown
): Promise<T> {
	const res = await fetch(`/api${path}`, {
		method,
		headers: { 'X-SpareRoom': '1', ...(body ? { 'Content-Type': 'application/json' } : {}) },
		body: body ? JSON.stringify(body) : undefined
	});
	const data = await res.json().catch(() => ({}));
	if (res.status === 401 && path !== '/login' && !path.startsWith('/safety')) {
		goto('/login');
	}
	if (!res.ok) {
		throw new ApiError(data.error ?? `Something went wrong (${res.status})`, res.status);
	}
	return data as T;
}

export type Health = 'good' | 'warn' | 'bad';

export interface Test {
	at: string;
	opId: number;
	path: string;
	status: '' | 'running' | 'ok' | 'failed';
	message?: string;
}

export interface Backup {
	plan: string;
	friend: string;
	paths: string[];
	health: Health;
	status: string;
	lastGoodMs: number;
	lastStatus: string;
	nextMs: number;
	protectedBytes: number;
	success30d: number;
	failed30d: number;
	test: Test;
	managed: boolean;
}

export interface Hosted {
	name: string;
	quotaBytes: number;
	usage: {
		exists: boolean;
		ownDataset: boolean;
		usedBytes: number;
		limitBytes: number;
		lastReceived: string;
	};
	hasLogin: boolean;
	health: Health;
	status: string;
}

export interface Held {
	id: string;
	owner: string;
	received: string;
	releaseFrom?: string;
	ready: boolean;
	code?: string;
}

export interface Problem {
	key: string;
	level: 'bad' | 'warn';
	title: string;
	detail: string;
	link: string;
}

export interface Overview {
	name: string;
	tailscaleAddr: string;
	alertSet: boolean;
	backrest: string;
	backups: Backup[] | null;
	hosted: Hosted[] | null;
	held: Held[] | null;
	split: { at: string; setId: string; holders: string[] } | null;
	hasPassword: boolean;
	problems: Problem[] | null;
	foldersRoot: string;
}

export const overview = () => api<Overview>('GET', '/overview');
