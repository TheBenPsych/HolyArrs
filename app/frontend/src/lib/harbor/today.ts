// Harbor's small words for time: a clock time, and how long ago.

/** clock says a time as "4:10 PM". */
export function clock(d: Date): string {
	return d.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
}

/** ago says how long ago in a few words: "just now", "12 minutes ago", "3 hours ago", "2 days ago". */
export function ago(iso: string | undefined, now: Date): string {
	const t = Date.parse(iso ?? '');
	if (!t) return '';
	const s = Math.max(0, (now.getTime() - t) / 1000);
	if (s < 90) return 'just now';
	if (s < 3600) return `${Math.round(s / 60)} minutes ago`;
	if (s < 5400) return 'an hour ago';
	if (s < 86400) return `${Math.round(s / 3600)} hours ago`;
	const d = Math.round(s / 86400);
	return d === 1 ? 'yesterday' : `${d} days ago`;
}
