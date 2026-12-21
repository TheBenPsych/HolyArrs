<!-- Harbor's History (redesign 4, batch 3, Ben 2026-12-21). Its name says what
     is new; under it every step of the Library by day, newest first
     (HarborPast). The find box looks through everything Harbor ever did. The
     recycle bin is a tab here (HarborBin). HolyArrs's full History, routine
     searches included, stays at ?old=1. -->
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
	const readTab = (v: string | null): Tab => (v === 'bin' ? 'bin' : readChip(v));
	let tab = $state<Tab>(readTab(page.url.searchParams.get('only')));
	let find = $state(page.url.searchParams.get('find') ?? '');
	const tabs = $derived<{ id: Tab; label: string }[]>([...HISTORY_CHIPS, ...(manager ? [{ id: 'bin' as const, label: 'Recycle bin' }] : [])]);
	const kinds = $derived(tab === 'bin' ? [] : tab === 'all' ? HISTORY_ALL : HISTORY_CHIPS.find((c) => c.id === tab)!.kinds);
	$effect(() => {
		tab = readTab(page.url.searchParams.get('only'));
	});

	const EMPTY: Record<HistoryChip, [string, string]> = {
		all: ['Nothing here yet', 'Everything Harbor does to your Library shows up here.'],
		arrived: ['Nothing has arrived yet', 'New files show up here as they land.'],
		better: ['No better copies yet', 'When Harbor swaps a file for a better one, it says so here.'],
		skipped: ['Nothing was turned away', 'Copies that fail the checks show up here with the reason.'],
		asked: ['No requests yet', 'Who asked for what, and what the answer was.'],
		subtitles: ['No subtitles found yet', 'Subtitles Harbor finds or fixes show up here.'],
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

<svelte:head><title>History · Harbor</title></svelte:head>

<section class="hh" data-testid="harbor-history">
	<header class="hb-head">
		<div><h1>{counts ? pastTitle(counts.today, counts.yesterday) : 'History'}</h1><p>What Harbor did, newest first</p></div>
		<label class="find"><Icon name="search" size={17} /><input type="search" placeholder={tab === 'bin' ? 'Find in the bin' : 'Find in all of History'} bind:value={find} aria-label="Find in History" /></label>
	</header>

	<nav class="hb-tabs" aria-label="Show">
		{#each tabs as t (t.id)}<a href={href(t.id)} aria-current={tab === t.id ? 'page' : undefined} onclick={(e) => pick(e, t.id)}>{t.label}</a>{/each}
	</nav>

	<div class="body">
		{#if tab === 'bin'}<HarborBin {find} />{:else}<HarborPast {kinds} {find} empty={EMPTY[tab]} />{/if}
	</div>
	{#if tab !== 'bin'}<p class="old">Looking for every search and check? <a href={to('/downloads/history?old=1')}>Open the full log</a></p>{/if}
</section>

<style>
	.hh { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.find { display: flex; align-items: center; gap: 10px; width: min(320px, 100%); height: 42px; padding: 0 14px; border-radius: var(--r-b); background: var(--surface-1); color: var(--text-muted); cursor: text; }
	.find:focus-within { box-shadow: var(--focus-ring); }
	.find input { flex: 1; min-width: 0; height: 100%; border: 0; background: none; color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); outline: none; }
	.find input::placeholder { color: var(--text-muted); opacity: 1; }
	.body { margin-top: 22px; }
	.old { margin: 26px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.old a { color: var(--accent-text); }
	@media (max-width: 767px) { .find { width: 100%; height: 46px; } }
</style>
