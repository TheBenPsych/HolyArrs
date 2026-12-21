import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { discoverFor } from '#lib/harbor/index.ts';

// Harbor: one Discover page replaced this one (redesign 4, batch 2). ?old=1 still opens it, and so do links to people, albums, genres and moods.
export function load({ url }: { url: URL }) {
	const go = discoverFor(url);
	if (go) redirect(307, resolve('/discover') + go.query);
}
