<!-- The tabs of a title you have (redesign 4, batch 4). Plain words in the
     order you use them: a show opens on Episodes, an artist on Albums, an
     album on Songs, a movie on About, and
     Subtitles is a tab of its own (it lost its button when HolyArrs 1.4 came
     in). HolyArrs keeps four panes; Subtitles is Harbor's fifth. The open tab
     is kept in the address, so Back and reload land on it. -->
<script lang="ts" module>
	import type { TitleTab } from '#lib/ui/title-tabs.ts';
	export type OwnTab = TitleTab | 'subtitles';
</script>

<script lang="ts">
	import { replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { TAB_NAMES, tabUrl, type TitleTabItem } from '#lib/ui/title-tabs.ts';

	let { tabs, value, kind, fallback, onchange }: { tabs: TitleTabItem[]; value: OwnTab; kind: 'movie' | 'show' | 'artist' | 'album'; /** The tab the address leaves out. */ fallback: TitleTab; onchange: (v: OwnTab) => void } = $props();

	const WORD = $derived<Record<OwnTab, string>>({ library: { movie: 'Files', show: 'Episodes', artist: 'Albums', album: 'Songs' }[kind], overview: 'About', subtitles: 'Subtitles', history: 'History', settings: 'Settings' });
	const order = $derived<OwnTab[]>(kind === 'movie' ? ['overview', 'library', 'subtitles', 'history', 'settings'] : ['library', 'overview', 'subtitles', 'history', 'settings']);
	const mine = $derived(order.filter((v) => (v === 'subtitles' ? (kind === 'movie' || kind === 'show') && tabs.some((t) => t.v === 'settings') : tabs.some((t) => t.v === v))));
	const alertOf = (v: OwnTab) => tabs.find((t) => t.v === v)?.alert;

	let shown: OwnTab | null = null;
	$effect(() => {
		const v = value;
		const first = shown === null;
		if (v === shown) return;
		shown = v;
		if (first) return;
		const url = tabUrl(location.href, (TAB_NAMES as string[]).includes(v) ? (v as TitleTab) : fallback, fallback);
		if (v === 'subtitles') url.searchParams.set('htab', v);
		else url.searchParams.delete('htab');
		replaceState(url, page.state);
	});

	function key(e: KeyboardEvent) {
		const step = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
		if (!step && e.key !== 'Home' && e.key !== 'End') return;
		e.preventDefault();
		const row = e.currentTarget as HTMLElement;
		const i = mine.indexOf(value);
		onchange(e.key === 'Home' ? mine[0] : e.key === 'End' ? mine[mine.length - 1] : mine[(i + step + mine.length) % mine.length]);
		requestAnimationFrame(() => row.querySelector<HTMLElement>('[aria-selected="true"]')?.focus());
	}
</script>

<!-- svelte-ignore a11y_interactive_supports_focus -->
<div class="tabs" id="h-library" role="tablist" aria-label="Parts of this page" tabindex="-1" data-testid="own-tabs" onkeydown={key}>
	{#each mine as v (v)}
		<button type="button" role="tab" aria-selected={value === v} tabindex={value === v ? 0 : -1} data-tab={v} onclick={() => onchange(v)}>{WORD[v]}{#if alertOf(v)}<em>{alertOf(v)}</em>{/if}</button>
	{/each}
</div>

<style>
	.tabs { display: flex; gap: 22px; overflow-x: auto; scrollbar-width: none; border-bottom: 1px solid var(--line); outline: none; }
	.tabs::-webkit-scrollbar { display: none; }
	button { flex: none; min-height: 44px; margin-bottom: -1px; padding: 0; border: 0; border-bottom: 2px solid transparent; border-radius: 0; background: none; color: var(--text-muted); font: 400 var(--fs-3)/1.2 var(--font-ui); white-space: nowrap; cursor: pointer; }
	button:hover { color: var(--text); }
	button[aria-selected='true'] { border-bottom-color: var(--accent); color: var(--text); font-weight: 500; }
	button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	em { margin-inline-start: 7px; color: var(--fail-text); font: 400 var(--fs-2)/1 var(--font-ui); }
	@media (max-width: 767px) { .tabs { position: sticky; top: 0; z-index: 5; background: var(--bg); } }
</style>
