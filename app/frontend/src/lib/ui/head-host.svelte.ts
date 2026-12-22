// Harbor: a layout that draws the page's name itself (Settings) hosts it here.
// PageHeader then hands over its title, line and buttons instead of drawing a
// second heading under the first.
import { getContext, setContext, untrack, type Snippet } from 'svelte';

const KEY = Symbol('head-host');

export interface HeadHost {
	title: string;
	sub: string;
	actions: Snippet | null;
}

export function hostHead(): HeadHost {
	const host = $state<HeadHost>({ title: '', sub: '', actions: null });
	setContext(KEY, host);
	return host;
}

/** For PageHeader: true when a layout draws the heading. The last page to say its name wins. */
export function hosted(get: () => { title: string; sub?: string; actions?: Snippet }): boolean {
	const host = getContext<HeadHost | undefined>(KEY);
	if (!host) return false;
	$effect.pre(() => {
		const mine = get();
		untrack(() => {
			host.title = mine.title;
			host.sub = mine.sub ?? '';
			host.actions = mine.actions ?? null;
		});
		return () =>
			untrack(() => {
				// A newer page may have taken over already.
				if (host.title === mine.title) Object.assign(host, { title: '', sub: '', actions: null });
			});
	});
	return true;
}
