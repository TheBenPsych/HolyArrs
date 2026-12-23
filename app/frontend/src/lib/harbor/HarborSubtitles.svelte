<!-- Harbor: the Subtitles page in the side menu (redesign 3 subtitle manager;
     redrawn in redesign 4, batch 4). Its name says how many videos still need
     subtitles, one line under it has the numbers, then tabs: Needs subtitles
     (everything still missing, and Glowfin's "Subtitles are wrong" reports,
     with why), Recently added, Timing fixed and Turned down. -->
<script lang="ts">
	import { everyWhileVisible } from './while-visible.ts';
	import HarborTide from './HarborTide.svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import HarborChooseSubs from './HarborChooseSubs.svelte';
	import HarborTimingFix from './HarborTimingFix.svelte';
	import { PAGE_TABS, agoWords, epCode, langWord, percent, readPageTab, subsTitle, type PageRow, type PageTab, type Stats } from './subtitles.ts';

	let stats = $state<Stats | null>(null);
	let rows = $state<PageRow[]>([]);
	let loaded = $state(false);
	let failed = $state('');
	let busy = $state(new Set<string>());
	let gettingAll = $state(false);
	let limit = $state(100);

	const tab = $derived<PageTab>(readPageTab(page.url.searchParams.get('tab')));

	async function load(t: PageTab) {
		try {
			const r = await api.get<{ stats: Stats; rows: PageRow[] }>(`/harbor/subtitles?tab=${t}`);
			// An answer for a tab that is no longer open does not belong on this one.
			if (t !== tab) return;
			stats = r.stats;
			rows = r.rows ?? [];
			failed = '';
		} catch (e) {
			if (t === tab) failed = message(e);
		} finally {
			if (t === tab) loaded = true;
		}
	}
	$effect(() => {
		const t = tab;
		loaded = false;
		rows = [];
		limit = 100;
		void load(t);
	});
	onMount(() => {
		const timer = everyWhileVisible(60_000, () => void load(tab));
		return () => timer();
	});

	const what = (r: PageRow) => [r.kind === 'movie' ? '' : epCode(r), r.language ? langWord(r.language) + (r.forced ? ' (signs and songs)' : '') : ''].filter(Boolean).join(', ');
	const rowKey = (r: PageRow, i: number) => `${r.file_id}-${r.language}-${r.forced ? 1 : 0}-${r.subtitle_id ?? 0}-${i}`;

	async function getIt(r: PageRow, k: string) {
		busy = new Set([...busy, k]);
		try {
			await api.post('/subtitles/search', { file_id: r.file_id });
			toasts.push(`Angler is looking for subtitles for ${r.title} ${epCode(r)}.`, 'info');
		} catch (e) {
			toasts.push('Angler could not start looking.', 'fail', { body: message(e) });
		} finally {
			const n = new Set(busy);
			n.delete(k);
			busy = n;
		}
	}
	async function getAll() {
		gettingAll = true;
		try {
			const r = await api.post<{ queued: number }>('/subtitles/missing/search', {});
			toasts.push(`Angler is looking for subtitles for ${r.queued.toLocaleString('en-US')} ${r.queued === 1 ? 'video' : 'videos'}.`, 'info');
		} catch (e) {
			toasts.push('Angler could not start looking.', 'fail', { body: message(e) });
		} finally {
			gettingAll = false;
		}
	}

	const s1 = $derived(stats);
	const sums = $derived(
		s1
			? [
					`${percent(s1.have_english, s1.files)} of ${s1.files.toLocaleString('en-US')} videos have English`,
					s1.timing_month ? `${s1.timing_month.toLocaleString('en-US')} timings fixed this month${s1.timing_self ? `, ${s1.timing_self === s1.timing_month ? 'all' : s1.timing_self.toLocaleString('en-US')} by itself` : ''}` : '',
					`Angler looks again every ${s1.look_hours === 1 ? 'hour' : `${s1.look_hours} hours`}`
				].filter(Boolean).join('. ') + '.'
			: 'What every video has, and what it still needs'
	);
	const EMPTY: Record<PageTab, [string, string]> = {
		needs: ['Nothing needs subtitles', 'Every video has the ones it wants.'],
		added: ['Nothing added yet', 'Subtitles Angler finds show up here, newest first.'],
		timing: ['No timing fixed yet', 'When lines come too early or too late, Angler moves them and says so here.'],
		turned: ['Nothing turned down', 'Subtitles you remove are kept here, so Angler never fetches them again.']
	};

	let chooseOpen = $state(false);
	let chooseFile = $state<number | null>(null);
	let heading = $state('');
	let timingOpen = $state(false);
	let timingId = $state<number | null>(null);
	let timingOld = $state(false);
	const headOf = (r: PageRow, extra = '') => [r.title, epCode(r), r.language ? langWord(r.language) : '', extra].filter(Boolean).join(', ');
	function choose(r: PageRow) {
		chooseFile = r.file_id;
		heading = headOf(r);
		chooseOpen = true;
	}
	function timing(r: PageRow) {
		timingId = r.subtitle_id ?? null;
		timingOld = tab === 'timing';
		heading = headOf(r, r.reported ?? '');
		chooseFile = r.file_id;
		timingOpen = true;
	}
</script>

<svelte:head><title>Subtitles · Angler</title></svelte:head>

<section class="sp" data-testid="harbor-subtitles">
	<header class="hb-head">
		<div><h1>{stats ? subsTitle(stats) : 'Subtitles'}</h1><p>{sums}</p></div>
		<div class="hb-acts">
			<a class="hb-btn" href={to('/settings/subtitles')}><Icon name="settings" size={16} />Sites and languages</a>
			{#if tab === 'needs' && (stats?.missing ?? 0) > 0}
				<button type="button" class="hb-btn y" disabled={gettingAll} onclick={() => void getAll()} data-testid="harbor-subs-get-all"><Icon name="search" size={17} />{gettingAll ? 'Starting…' : 'Get all missing'}</button>
			{/if}
		</div>
	</header>

	{#if stats}
		<div class="notes">
			{#each stats.broken_sites ?? [] as b (b.id)}<p class="hb-note bad" role="alert" data-testid="harbor-subs-broken-site"><Icon name="alert" size={17} /><span><b>{b.name}</b> {b.words}</span><a href={to('/settings/subtitles')}>Fix it</a></p>{/each}
			{#if stats.watch_only}<p class="hb-note"><Icon name="eye" size={17} /><span>Angler is only watching your media folder for now. These lists are real, but Angler saves and fixes nothing until the switch-over. Bazarr still does that.</span></p>{/if}
			{#if !stats.listens}<p class="hb-note"><Icon name="sound" size={17} /><span>This Angler cannot listen to the audio yet, so timing is not checked by itself. It comes with the next Angler update.</span></p>{/if}
			{#if !stats.translates}<p class="hb-note"><Icon name="translate" size={17} /><span>To translate when there is no English, Angler needs a translator. <a href={to('/settings/subtitles')}>Add one in Subtitle settings</a></span></p>{/if}
		</div>
	{/if}

	<nav class="hb-tabs" aria-label="Subtitle lists">
		{#each PAGE_TABS as x (x.id)}<a href={x.id === 'needs' ? to('/subtitles') : to(`/subtitles?tab=${x.id}`)} aria-current={tab === x.id ? 'page' : undefined}>{x.label}{#if x.id === 'needs' && stats?.missing}<em>{stats.missing.toLocaleString('en-US')}</em>{/if}</a>{/each}
	</nav>

	{#if failed && !rows.length}
		<div class="hb-empty"><b>Angler could not load this list</b>{failed} <button type="button" class="hb-btn" onclick={() => void load(tab)}>Try again</button></div>
	{:else if loaded && !rows.length}
		<div class="hb-empty"><b>{EMPTY[tab][0]}</b>{EMPTY[tab][1]}</div>
	{:else if rows.length}
		<div class="hb-deck" role="list" aria-label="Subtitles">
			{#each rows.slice(0, limit) as r, i (rowKey(r, i))}
				{@const k = rowKey(r, i)}
				{@const link = r.title_id ? to(`/library/${r.title_id}?htab=subtitles`) : undefined}
				<div class="hb-row ask" role="listitem" data-testid="harbor-subs-page-row">
					<span class="c"><HarborTide src={r.art} name={r.title} width={44} /></span>
					<div class="g">
						{#if link}<a href={link}><b>{r.title}</b></a>{:else}<b>{r.title}</b>{/if}
						{#if what(r)}<small>{what(r)}</small>{/if}
						<small class="why" class:rep={!!r.reported}>{r.why}{#if tab !== 'needs' && r.at}, {agoWords(r.at)}{/if}</small>
					</div>
					{#if tab === 'needs' && r.file_id}
						<div class="hb-acts">
							<button type="button" class="hb-btn y" disabled={busy.has(k)} onclick={() => void getIt(r, k)}>{busy.has(k) ? 'Looking…' : 'Get it for me'}</button>
							<button type="button" class="hb-btn" onclick={() => choose(r)}>Choose one</button>
						</div>
					{:else if (tab === 'added' || tab === 'timing') && r.subtitle_id}
						<div class="hb-acts">
							<button type="button" class="hb-btn" onclick={() => timing(r)}>Fix the timing</button>
							<button type="button" class="hb-btn q" onclick={() => choose(r)}>Choose another</button>
						</div>
					{/if}
				</div>
			{/each}
		</div>
		{#if rows.length > limit}<div class="more"><button type="button" class="hb-btn" onclick={() => (limit += 100)}>Show more ({(rows.length - limit).toLocaleString('en-US')} left)</button></div>{/if}
	{:else}
		<div class="hb-empty">Reading…</div>
	{/if}
</section>

<HarborChooseSubs bind:open={chooseOpen} fileId={chooseFile} {heading} onpicked={() => void load(tab)} />
<HarborTimingFix bind:open={timingOpen} subtitleId={timingId} {heading} hasOld={timingOld} watchOnly={!!stats?.watch_only} ondone={() => void load(tab)}
	onfindother={() => { chooseOpen = true; }} />

<style>
	.sp { min-width: 0; padding-bottom: 64px; color: var(--text); font-family: var(--font-ui); }
	.notes { display: grid; gap: 8px; margin-bottom: 14px; }
	.notes:empty { display: none; }
	.hb-tabs { margin-bottom: 20px; }
	.hb-row .c { width: 44px; }
	.why.rep { color: var(--wait-text); }
	.more { display: grid; place-items: center; padding-top: 24px; }
	/* On a wide screen the reason stands in its own column, so the eye can run down it. */
	@media (min-width: 1100px) {
		.g { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); column-gap: 28px; align-items: center; }
		.g > :is(a, b, small:not(.why)) { grid-column: 1; }
		.g .why { grid-column: 2; grid-row: 1 / span 2; margin: 0; }
	}
	@media (max-width: 767px) {
		.hb-head .hb-acts { width: 100%; }
		.hb-head .hb-btn { flex: 1; }
		.hb-row.ask .hb-acts { padding-inline-start: 59px; }
	}
</style>
