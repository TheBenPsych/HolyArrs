<!-- What Angler tried for one stuck title, oldest first, then what it does
     next. The Stuck page and the "Choose a copy" drawer both show it. -->
<script lang="ts">
	import { api } from '#lib/core/api.ts';
	import type { EventPage, EventRecord } from '#lib/core/types.ts';
	import { STORY_QUERY, clockWords, epShort, storyOf, type ProblemItem } from './activity.ts';

	let { p }: { p: ProblemItem } = $props();
	let events = $state.raw<EventRecord[]>([]);
	// Plain values, so a list that is only read again (every few seconds while
	// something downloads) does not empty the story and fetch it again.
	const key = $derived(p.key);
	const titleId = $derived(p.titleId);
	const what = $derived(p.what);
	const news = $derived(`${p.reason}|${p.retryAt ?? ''}`);
	let shown = '';

	async function read(id: number, what: string, still: () => boolean) {
		const from = new Date(Date.now() - 4 * 86_400_000).toISOString().slice(0, 10);
		const got = await api.get<EventPage>(`/events?title=${id}&kind=${STORY_QUERY}&from=${from}&limit=60`).then((r) => r.events ?? [], () => null);
		if (!got || !still()) return;
		// Keep this episode's own lines (and the show's season packs) when it is one: same last number.
		const want = /(\d+)\D*$/.exec(what.split(',')[0] ?? '')?.[1];
		events = got.filter((e) => !want || !e.episode || /(\d+)\D*$/.exec(epShort(e.episode))?.[1] === want);
	}
	$effect(() => {
		void news;
		let on = true;
		const about = `${key}|${titleId}|${what}`;
		if (about !== shown) events = [];
		shown = about;
		if (titleId) void read(titleId, what, () => on);
		return () => (on = false);
	});
	const lines = $derived(storyOf(events, p));
</script>

<ul data-testid="harbor-story">
	{#each lines as l, i (i)}
		<li class={l.tone}><i></i><span>{l.text}</span><time>{l.tone === 'next' ? 'Next' : l.at ? clockWords(new Date(l.at)) : ''}</time></li>
	{/each}
</ul>

<style>
	ul { display: grid; gap: 12px; margin: 8px 0 0; padding: 0; list-style: none; font-family: var(--font-ui); }
	li { display: grid; grid-template-columns: 8px 1fr auto; gap: 12px; align-items: start; color: var(--text-muted); font-size: var(--fs-2); line-height: 1.45; }
	span { min-width: 0; overflow-wrap: anywhere; }
	i { width: 8px; height: 8px; border-radius: 50%; margin-top: 7px; background: var(--line-strong); }
	.fail i { background: var(--fail); }
	.ok i, .next i { background: var(--ok); }
	.next { color: var(--text); }
	time { white-space: nowrap; }
</style>
