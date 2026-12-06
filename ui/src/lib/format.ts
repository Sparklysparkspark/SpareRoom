// Small helpers for showing numbers and times in plain words.

/** Sizes in decimal units, matching how drives are sold (1 TB = 1000 GB). */
export function size(bytes: number): string {
	if (!bytes) return '0 GB';
	const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
	let i = 0;
	let n = bytes;
	while (n >= 1000 && i < units.length - 1) {
		n /= 1000;
		i++;
	}
	return `${n >= 100 || i === 0 ? Math.round(n) : n.toFixed(1)} ${units[i]}`;
}

export function ago(when: string | number | Date): string {
	const t = new Date(when).getTime();
	if (!t || t < 0) return 'never';
	const s = (Date.now() - t) / 1000;
	if (s < 60) return 'just now';
	if (s < 3600) return `${Math.round(s / 60)} min ago`;
	if (s < 172800) return `${Math.round(s / 3600)} hours ago`;
	return `${Math.round(s / 86400)} days ago`;
}

export function when(t: string | number | Date): string {
	return new Date(t).toLocaleString(undefined, {
		weekday: 'short',
		month: 'short',
		day: 'numeric',
		hour: 'numeric',
		minute: '2-digit'
	});
}

export function title(name: string): string {
	return name ? name[0].toUpperCase() + name.slice(1) : name;
}

export const healthWord = { good: 'All good', warn: 'Needs a look', bad: 'Needs attention' };

/** A strong, readable password: 6 groups of 4 letters and digits. */
export function makePassword(): string {
	const alphabet = 'abcdefghjkmnpqrstuvwxyz23456789'; // no look-alikes (l, 1, o, 0, i)
	const bytes = new Uint8Array(24);
	crypto.getRandomValues(bytes);
	const chars = [...bytes].map((b) => alphabet[b % alphabet.length]);
	return Array.from({ length: 6 }, (_, i) => chars.slice(i * 4, i * 4 + 4).join('')).join('-');
}

/** Copy text. Works on plain http:// on the home network, where the modern clipboard API is off. */
export async function copy(text: string): Promise<boolean> {
	try {
		if (navigator.clipboard && window.isSecureContext) {
			await navigator.clipboard.writeText(text);
			return true;
		}
	} catch {
		// fall through to the old way
	}
	const area = document.createElement('textarea');
	area.value = text;
	area.style.position = 'fixed';
	area.style.opacity = '0';
	document.body.appendChild(area);
	area.select();
	const ok = document.execCommand('copy');
	area.remove();
	return ok;
}
