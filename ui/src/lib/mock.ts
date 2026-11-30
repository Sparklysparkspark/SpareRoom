// Fake data for the UI prototype. Nothing here talks to a real NAS yet.

export type Health = 'good' | 'warn' | 'bad';

export interface Person {
	id: string;
	name: string;
	nas: string;
	health: Health;
	online: boolean;
	lastSeen: string;
	note: string;
}

export interface Flow {
	from: string;
	to: string;
	lastBackup: string;
	health: Health;
}

export const me = 'judah';

export const people: Person[] = [
	{ id: 'judah', name: 'You', nas: 'spareroom-judah', health: 'good', online: true, lastSeen: 'now', note: 'Backed up 3 hours ago' },
	{ id: 'sam', name: 'Sam', nas: 'spareroom-sam', health: 'good', online: true, lastSeen: '2 min ago', note: 'All good' },
	{ id: 'alex', name: 'Alex', nas: 'spareroom-alex', health: 'warn', online: true, lastSeen: '5 min ago', note: 'Almost out of room at your place' },
	{ id: 'jordan', name: 'Jordan', nas: 'spareroom-jordan', health: 'bad', online: false, lastSeen: '3 days ago', note: 'NAS offline for 3 days' }
];

export const flows: Flow[] = [
	{ from: 'judah', to: 'sam', lastBackup: '3 hours ago', health: 'good' },
	{ from: 'judah', to: 'jordan', lastBackup: '3 days ago', health: 'bad' },
	{ from: 'sam', to: 'judah', lastBackup: '1 hour ago', health: 'good' },
	{ from: 'alex', to: 'judah', lastBackup: '6 hours ago', health: 'warn' },
	{ from: 'alex', to: 'sam', lastBackup: '6 hours ago', health: 'good' },
	{ from: 'jordan', to: 'sam', lastBackup: '3 days ago', health: 'bad' }
];

export const myFolders = [
	{ name: 'Photos', path: 'tank/photos', sizeTB: 1.4 },
	{ name: 'Family videos', path: 'tank/videos/family', sizeTB: 0.5 },
	{ name: 'Documents', path: 'tank/documents', sizeTB: 0.2 }
];

export const myCopies = [
	{ friend: 'sam', name: 'Sam', lastBackup: '3 hours ago', versions: 41, health: 'good' as Health, usedTB: 2.3 },
	{ friend: 'jordan', name: 'Jordan', lastBackup: '3 days ago', versions: 38, health: 'bad' as Health, usedTB: 2.3 }
];

// Your spare room: total space you've set aside, and each guest's share.
export const spareRoom = {
	totalTB: 6,
	guests: [
		{ id: 'sam', name: 'Sam', quotaTB: 2, usedTB: 1.1 },
		{ id: 'alex', name: 'Alex', quotaTB: 1.5, usedTB: 1.38 }
	]
};

export const pendingRequests = [
	{ id: 'r1', from: 'Alex', askTB: 0.5, message: "I'm almost out of room at your place. Could I get a little more?" }
];

export const recovery = {
	kitPrinted: true,
	kitDate: 'Nov 28, 2026',
	pieces: [
		{ name: 'Sam', holding: true },
		{ name: 'Jordan', holding: true },
		{ name: 'Alex', holding: false }
	],
	needed: 2
};

export const healthWord: Record<Health, string> = {
	good: 'All good',
	warn: 'Needs a look',
	bad: 'Problem'
};

export function personById(id: string) {
	return people.find((p) => p.id === id)!;
}
