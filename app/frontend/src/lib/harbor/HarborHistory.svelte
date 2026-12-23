<!-- Angler's History: every step of the Library by day, newest first
     (HarborPast). The find box looks through everything Angler ever did. The
     recycle bin (HarborBin, ?only=bin) is a page of its own in the menu.
     HolyArrs's full History, routine searches included, stays at ?old=1. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { EventPage } from '#lib/core/types.ts';
	import HarborBin from './HarborBin.svelte';
	import HarborPast from './HarborPast.svelte';
	import { HISTORY_ALL, HISTORY_CHIPS, readChip, type HistoryChip } from './activity.ts';
	import { pastTitle } from './past.ts';

	type Tab = HistoryChip | 'bin';
	const manager = $derived(session.can('manage_library'));
	const readTab = (v: string | null): Tab => (v === 'bin' && manager ? 'bin' : readChip(v));
	let tab = $state<Tab>(readTab(page.url.searchParams.get('only')));
	let find = $state(page.url.searchParams.get('find') ?? '');
	const kinds = $derived(tab === 'bin' ? [] : tab === 'all' ? HISTORY_ALL : HISTORY_CHIPS.find((c) => c.id === tab)!.kinds);
	$effect(() => {
		tab = readTab(page.url.searchParams.get('only'));
	});

	const EMPTY: Record<HistoryChip, [string, string]> = {
		all: ['Nothing here yet', 'Everything Angler does to your Library shows up here.'],
		arrived: ['Nothing has arrived yet', 'New files show up here as they land.'],
		better: ['No better copies yet', 'When Angler swaps a file for a better one, it says so here.'],
		skipped: ['Nothing was turned away', 'Copies that fail the checks show up here with the reason.'],
		asked: ['No requests yet', 'Who asked for what, and what the answer was.'],
		subtitles: ['No subtitles found yet', 'Subtitles Angler finds or fixes show up here.'],
		removed: ['Nothing was removed', 'Files that leave the disk show up here, and can come back from the recycle bin.']
	};

	function href(t: Tab): string {
		const u = new URL(page.url.href);
		u.searchParams.delete('title');
		if (t === 'all') u.searchParams.delete('only');
		else u.searchParams.set('only', t);
		return u.pathname + u.search;
	}
	function pick(e: MouseEvent, t: Tab) {
		if (e.ctrlKey || e.metaKey || e.shiftKey) return;
		e.preventDefault();
		replaceState(href(t), page.state);
		tab = t;
	}

	// ---------- The sentence at the top ----------
	let counts = $state<{ today: number; yesterday: number } | null>(null);
	async function count() {
		const d = new Date();
		const today = new Date(d.getFullYear(), d.getMonth(), d.getDate()).toISOString();
		const before = new Date(d.getFullYear(), d.getMonth(), d.getDate() - 1).toISOString();
		const n = (q: string) => api.get<EventPage>(`/events?kind=import_done,import_partly_done&limit=1&${q}`).then((r) => r.total ?? 0);
		try {
			const [a, b] = await Promise.all([n(`from=${encodeURIComponent(today)}`), n(`from=${encodeURIComponent(before)}&to=${encodeURIComponent(today)}`)]);
			counts = { today: a, yesterday: b };
		} catch {
			// The list says what is wrong; the name stays plain.
		}
	}
	onMount(() => {
		void count();
		let soon: ReturnType<typeof setTimeout> | undefined;
		const off = live.on('import', () => {
			clearTimeout(soon);
			soon = setTimeout(() => void count(), 2500);
		});
		return () => (off(), clearTimeout(soon));
	});
</script>

<svelte:head><title>{tab === 'bin' ? 'Recycle bin' : 'History'} · Angler</title></svelte:head>

<section class="hh" data-testid="harbor-history">
	<header class="hb-head">
		{#if tab === 'bin'}<div><h1>Recycle bin</h1><p>Removed files and old copies, until they are gone for good</p></div>
		{:else}<div><h1>History</h1><p>{counts ? pastTitle(counts.today, counts.yesterday) : 'What Angler did, newest first'}</p></div>{/if}
		<label class="hb-find"><Icon name="search" size={17} /><input type="search" placeholder={tab === 'bin' ? 'Find in the bin' : 'Search all of it'} bind:value={find} aria-label={tab === 'bin' ? 'Find in the recycle bin' : 'Find in History'} /></label>
	</header>

	{#if tab !== 'bin'}
		<nav class="hb-chips" aria-label="Show">
			{#each HISTORY_CHIPS as t (t.id)}<a href={href(t.id)} aria-current={tab === t.id ? 'page' : undefined} onclick={(e) => pick(e, t.id)}>{t.label}</a>{/each}
		</nav>
	{/if}

	<div class="body">
		{#if tab === 'bin'}<HarborBin {find} />{:else}<HarborPast {kinds} {find} empty={EMPTY[tab]} />{/if}
	</div>
	{#if tab !== 'bin'}<p class="old">Looking for every search and check? <a href={to('/downloads/history?old=1')}>Open the full log</a></p>{/if}
</section>

<style>
	.hh { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.hb-find { width: min(320px, 100%); }
	.body { margin-top: 20px; }
	.old { margin: 26px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.old a { color: var(--accent-text); }
	@media (max-width: 767px) { .hb-find { width: 100%; } }
</style>
