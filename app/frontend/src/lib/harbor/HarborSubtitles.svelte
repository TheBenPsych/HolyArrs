<!-- Harbor: the Subtitles page in the side menu (redesign 3 subtitle
     manager; Ben 2026-11-30). Replaces Bazarr's missing and history pages.
     Four numbers on top, then tabs: Needs subtitles (everything still
     missing, and Glowfin's "Subtitles are wrong" reports, with why),
     Recently added, Timing fixed and Turned down. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import HarborGlyph from './HarborGlyph.svelte';
	import HarborChooseSubs from './HarborChooseSubs.svelte';
	import HarborTimingFix from './HarborTimingFix.svelte';
	import { PAGE_TABS, agoWords, epCode, langWord, percent, readPageTab, type PageRow, type PageTab, type Stats } from './subtitles.ts';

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
			stats = r.stats;
			rows = r.rows ?? [];
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		const t = tab;
		loaded = false;
		limit = 100;
		void load(t);
	});
	onMount(() => {
		const timer = setInterval(() => void load(tab), 60_000);
		return () => clearInterval(timer);
	});

	const KIND = (r: PageRow) => (r.anime ? { word: 'Anime', c: 'var(--sea-anime)' } : r.kind === 'movie' ? { word: 'Movie', c: 'var(--sea-movies)' } : { word: 'Show', c: 'var(--sea-shows)' });
	const what = (r: PageRow) => [r.kind === 'movie' ? '' : epCode(r), r.language ? langWord(r.language) + (r.forced ? ' forced' : '') : ''].filter(Boolean).join(' · ');
	const rowKey = (r: PageRow, i: number) => `${r.file_id}-${r.language}-${r.forced ? 1 : 0}-${r.subtitle_id ?? 0}-${i}`;

	async function getIt(r: PageRow, k: string) {
		busy = new Set([...busy, k]);
		try {
			await api.post('/subtitles/search', { file_id: r.file_id });
			toasts.push(`Harbor is looking for subtitles for ${r.title} ${epCode(r)}.`, 'info');
		} catch (e) {
			toasts.push('Harbor could not start looking.', 'fail', { body: message(e) });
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
			toasts.push(`Harbor is looking for subtitles for ${r.queued.toLocaleString('en-US')} ${r.queued === 1 ? 'video' : 'videos'}.`, 'info');
		} catch (e) {
			toasts.push('Harbor could not start looking.', 'fail', { body: message(e) });
		} finally {
			gettingAll = false;
		}
	}

	let chooseOpen = $state(false);
	let chooseFile = $state<number | null>(null);
	let heading = $state('');
	let timingOpen = $state(false);
	let timingId = $state<number | null>(null);
	let timingOld = $state(false);
	const headOf = (r: PageRow, extra = '') => [r.title, epCode(r), r.language ? langWord(r.language) : '', extra].filter(Boolean).join(' · ');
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

<svelte:head><title>Subtitles · Harbor</title></svelte:head>

<section class="sp" data-testid="harbor-subtitles">
	<header class="sp-head">
		<span class="sp-ico" aria-hidden="true"><Icon name="subtitle" size={22} /></span>
		<h1>Subtitles</h1>
		<span class="sp-sub">Replaces Bazarr</span>
		<span class="grow"></span>
		<a class="btn" href={to('/settings/subtitles')}><Icon name="settings" size={16} />Subtitle settings</a>
		{#if tab === 'needs' && (stats?.missing ?? 0) > 0}
			<button type="button" class="btn primary" disabled={gettingAll} onclick={() => void getAll()} data-testid="harbor-subs-get-all"><HarborGlyph name="wand" size={16} />{gettingAll ? 'Starting…' : 'Get all missing'}</button>
		{/if}
	</header>

	<nav class="sp-tabs" aria-label="Subtitle lists">
		{#each PAGE_TABS as x (x.id)}
			<a href={x.id === 'needs' ? to('/subtitles') : to(`/subtitles?tab=${x.id}`)} class:on={tab === x.id} aria-current={tab === x.id ? 'page' : undefined}>
				{x.label}{#if x.id === 'needs' && stats}<b>{(stats.missing + stats.reported).toLocaleString('en-US')}</b>{/if}
			</a>
		{/each}
	</nav>

	{#if stats}
		<div class="tiles">
			<div class="tile"><span>Have English</span><b>{percent(stats.have_english, stats.files)}</b><small>{stats.have_english.toLocaleString('en-US')} of {stats.files.toLocaleString('en-US')}</small></div>
			<div class="tile"><span>Missing</span><b>{stats.missing.toLocaleString('en-US')}</b><small>Harbor looks every {stats.look_hours} {stats.look_hours === 1 ? 'hour' : 'hours'}</small></div>
			<div class="tile"><span>Timing fixed</span><b>{stats.timing_month.toLocaleString('en-US')}</b><small>this month, {stats.timing_self.toLocaleString('en-US')} by itself</small></div>
			<div class="tile"><span>Turned down</span><b>{stats.turned_down.toLocaleString('en-US')}</b><small>never fetched again</small></div>
		</div>
		{#if stats.watch_only}<p class="note"><Icon name="eye" size={15} />Harbor is only watching your media folder for now. These lists are real, but Harbor saves and fixes nothing until the switch-over; Bazarr still does that.</p>{/if}
		{#if !stats.listens}<p class="note"><Icon name="sound" size={15} />This Harbor cannot listen to the audio yet, so timing is not checked by itself. It comes with the next Harbor update.</p>{/if}
		{#if !stats.translates}<p class="note"><Icon name="translate" size={15} />To translate when there is no English, Harbor needs a translator. Add one in <a href={to('/settings/subtitles')}>Subtitle settings</a>.</p>{/if}
	{/if}

	{#if failed && !rows.length}
		<div class="empty"><p>Harbor could not load this list: {failed}</p><button type="button" class="btn" onclick={() => void load(tab)}>Try again</button></div>
	{:else if loaded && !rows.length}
		<p class="empty">{tab === 'needs' ? 'Nothing needs subtitles. Everything has the ones it wants.' : tab === 'added' ? 'Harbor has not added any subtitles yet.' : tab === 'timing' ? 'No timing has been fixed yet.' : 'Nothing has been turned down.'}</p>
	{:else if rows.length}
		<div class="tbl" role="table" aria-label="Subtitles">
			<div class="tr th" role="row"><span role="columnheader"></span><span role="columnheader">What</span><span role="columnheader" class="c-why">{tab === 'needs' ? 'Why' : tab === 'turned' ? 'Why' : 'What happened'}</span><span role="columnheader"></span></div>
			{#each rows.slice(0, limit) as r, i (rowKey(r, i))}
				{@const k = rowKey(r, i)}
				{@const kd = KIND(r)}
				<div class="tr" class:rep={!!r.reported} role="row" data-testid="harbor-subs-page-row">
					<span class="c-art" role="cell">{#if r.art}<img src={sized(r.art, 'poster', 92)} alt="" loading="lazy" decoding="async" />{:else}<span class="blank"></span>{/if}</span>
					<span class="c-what" role="cell">
						{#if r.title_id}<a href={to(`/library/${r.title_id}?htab=subtitles`)}>{r.title}</a>{:else}<b>{r.title}</b>{/if}
						<small><i style:--c={kd.c}></i><em style:color={kd.c}>{kd.word}</em>{what(r)}</small>
					</span>
					<span class="c-why" role="cell">{r.why}{#if tab !== 'needs' && r.at}<small> · {agoWords(r.at)}</small>{/if}</span>
					<span class="c-acts" role="cell">
						{#if tab === 'needs' && r.file_id}
							<button type="button" class="btn sm" disabled={busy.has(k)} onclick={() => void getIt(r, k)}><HarborGlyph name="wand" size={15} />{busy.has(k) ? 'Looking…' : 'Get it for me'}</button>
							<button type="button" class="btn sm" onclick={() => choose(r)}><HarborGlyph name="hand" size={15} />Choose subtitles</button>
						{:else if (tab === 'added' || tab === 'timing') && r.subtitle_id}
							<button type="button" class="btn sm" onclick={() => timing(r)}><Icon name="clock" size={15} />Fix the timing</button>
							<button type="button" class="btn sm" onclick={() => choose(r)}><HarborGlyph name="hand" size={15} />Choose other</button>
						{/if}
					</span>
				</div>
			{/each}
		</div>
		{#if rows.length > limit}<div class="more"><button type="button" class="btn" onclick={() => (limit += 100)}>Show more ({(rows.length - limit).toLocaleString('en-US')} left)</button></div>{/if}
	{:else}
		<p class="empty">Loading…</p>
	{/if}
</section>

<HarborChooseSubs bind:open={chooseOpen} fileId={chooseFile} {heading} onpicked={() => void load(tab)} />
<HarborTimingFix bind:open={timingOpen} subtitleId={timingId} {heading} hasOld={timingOld} watchOnly={!!stats?.watch_only} ondone={() => void load(tab)}
	onfindother={() => { chooseOpen = true; }} />

<style>
	.sp { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; padding: 8px 0 64px; font: 400 var(--fs-2)/1.4 var(--font-ui); color: var(--text); }
	.grow { flex: 1; }
	.sp-head { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.sp-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-subtitles) 16%, transparent); color: var(--sea-subtitles); }
	.sp-head h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.sp-sub { color: var(--text-muted); font-size: var(--fs-3); padding-top: 6px; }
	.sp-tabs { display: flex; gap: 28px; border-bottom: 1px solid var(--line); overflow-x: auto; scrollbar-width: none; }
	.sp-tabs a { flex: none; display: flex; align-items: center; gap: 8px; padding: 6px 0 14px; border-bottom: 2px solid transparent; margin-bottom: -1px; color: var(--text-muted); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; }
	.sp-tabs a.on { color: var(--text); border-bottom-color: var(--text); }
	.sp-tabs b { min-width: 22px; height: 22px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-b); background: var(--sea-subtitles); color: #241800; font: 600 var(--fs-1)/1 var(--font-ui); }
	.tiles { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
	.tile { display: grid; gap: 6px; padding: 16px 18px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); }
	.tile span { color: var(--text-muted); font-size: var(--fs-2); }
	.tile b { font: 600 var(--fs-5)/1.1 var(--font-ui); }
	.tile small { color: var(--text-muted); font-size: var(--fs-2); }
	.note { margin: 0; display: flex; gap: 8px; align-items: flex-start; padding: 10px 12px; border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); font-size: var(--fs-2); }
	.note a { color: var(--accent-text); }
	.tbl { border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; background: var(--surface-1); }
	.tr { display: grid; grid-template-columns: 52px minmax(180px, 1.3fr) minmax(200px, 1.7fr) auto; gap: 16px; align-items: center; min-height: 72px; padding: 0 18px; border-top: 1px solid var(--line); }
	.tr.th { min-height: 44px; border-top: 0; color: var(--text-faint); font-size: var(--fs-2); }
	.tr:not(.th):hover { background: var(--surface-2); }
	.tr.rep { background: color-mix(in srgb, var(--sea-subtitles) 7%, transparent); }
	.c-art img, .c-art .blank { width: 38px; height: 56px; object-fit: cover; border-radius: var(--r-s); display: block; background: var(--surface-3); }
	.c-what { display: grid; gap: 3px; min-width: 0; }
	.c-what a, .c-what b { color: var(--text); font-weight: 500; text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.c-what a:hover { text-decoration: underline; }
	.c-what small { display: flex; align-items: center; gap: 7px; color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.c-what small i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); flex: none; }
	.c-what small em { font-style: normal; }
	.c-why { color: var(--text); }
	.c-why small { color: var(--text-faint); }
	.c-acts { display: flex; gap: 6px; justify-content: flex-end; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { height: 36px; padding: 0 14px; background: transparent; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn:focus-visible, .sp-tabs a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.empty { display: grid; justify-items: start; gap: 10px; margin: 24px 0; color: var(--text-muted); font-size: var(--fs-3); }
	.more { display: grid; place-items: center; }
	@media (max-width: 1100px) { .tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
	@media (max-width: 900px) {
		.tr { grid-template-columns: 44px minmax(0, 1fr) auto; padding: 10px 14px; }
		.c-why { grid-column: 2 / 4; grid-row: 2; color: var(--text-muted); font-size: var(--fs-2); }
		.tr.th .c-why { display: none; }
		.c-art { grid-row: 1 / span 2; }
		.c-acts .btn.sm { width: 38px; padding: 0; justify-content: center; font-size: 0; gap: 0; }
		.sp-ico, .sp-sub { display: none; }
	}
</style>
