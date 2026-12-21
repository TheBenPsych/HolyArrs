import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';

// Harbor: the recycle bin is a tab of History (redesign 4, batch 3). ?old=1 still opens this page.
export function load({ url }: { url: URL }) {
	if (url.searchParams.get('old') === '1') return;
	const title = Number(url.searchParams.get('title')) || 0;
	redirect(307, `${resolve('/downloads/history')}?only=bin${title ? `&title=${title}` : ''}`);
}
