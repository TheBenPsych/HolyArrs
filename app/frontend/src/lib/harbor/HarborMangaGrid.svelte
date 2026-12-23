<!-- Harbor: one manga (Ben 2026-11-30; redrawn in redesign 4, batch 5). The same
     top as every title, then its chapters as small squares: here, missing, new
     this week, and where Ben is reading in Glowfin. A long series opens on the
     hundred you are in. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { gotLine, type MangaGot } from './manga.ts';
	import { blocks, fillLine, firstBlock, mangaSay, mangaTide, nextLine } from './manga-page.ts';
	import { gridCells, type MangaGrid } from './media.ts';
	import HarborTop from './HarborTop.svelte';

	let { title }: { title: string } = $props();

	type Reading = { at: number | null; unit?: string | null; readTo?: number | null };
	let grid = $state<MangaGrid | null>(null);
	let failed = $state('');
	let reading = $state<Reading | null>(null);
	let busy = $state('');
	let picked = $state<number | null>(null);

	async function load() {
		failed = '';
		try {
			grid = await api.get<MangaGrid>(`/harbor/manga/series?title=${encodeURIComponent(title)}`);
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => {
		void load();
		void api.get<Reading>(`/harbor/media/reading?name=${encodeURIComponent(title)}`).then((r) => (reading = r), () => (reading = null));
	});

	const readingAt = $derived(reading?.unit === 'ch' && reading.at !== null ? reading.at : null);
	const cells = $derived(grid ? gridCells(grid, readingAt) : []);
	const groups = $derived(blocks(cells));
	const shown = $derived(groups.find((g) => g.id === picked) ?? groups.find((g) => g.id === firstBlock(groups)));
	const say = $derived(grid ? mangaSay(grid) : null);
	const fresh = $derived(cells.some((c) => c.isNew));
	const facts = $derived(grid ? [readingAt !== null ? `You are at chapter ${readingAt}.` : reading?.at ? `You are at volume ${reading.at}.` : '', nextLine(grid)].filter(Boolean) : []);

	async function check() {
		busy = 'check';
		try {
			const r = await api.post<MangaGot>('/harbor/manga/check', { title: grid?.title ?? title });
			toasts.push(gotLine(r), r.error ? 'fail' : 'ok');
			await load();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
	async function stop() {
		busy = 'stop';
		try {
			await api.del(`/harbor/manga/follow?title=${encodeURIComponent(grid?.title ?? title)}`);
			toasts.push(`Stopped following ${title}. What is here stays.`, 'ok');
			await load();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
</script>

{#snippet small()}{facts.join(' ')}{/snippet}
{#snippet does()}
	{#if grid?.following}
		<button type="button" class="hb-btn" class:y={!!grid.missing.length} disabled={!!busy} onclick={() => void check()}><Icon name="refresh" size={17} />{busy === 'check' ? 'Asking every site…' : grid.missing.length ? 'Look for the missing ones' : 'Check for new chapters'}</button>
		<button type="button" class="hb-btn" disabled={!!busy} onclick={() => void stop()}>Stop following</button>
	{:else}
		<a class="hb-btn y" href={to(`/discover?kind=manga&q=${encodeURIComponent(title)}`)}><Icon name="search" size={17} />Find more chapters</a>
	{/if}
{/snippet}

<div class="one" data-testid="harbor-manga-grid">
	{#if failed}
		<div class="hb-empty"><b>Angler could not open this series</b>{failed}<p><a class="hb-btn" href={to('/library?kind=manga')}>All manga</a></p></div>
	{:else if !grid || !say}
		<p class="hb-empty" aria-busy="true">Reading the shelf…</p>
	{:else}
		<HarborTop
			name={grid.title} row="manga" crumbs={[{ href: to('/library?kind=manga'), label: 'Manga' }]}
			cover={to(`/api/v1/harbor/manga/shelf-cover?series=${encodeURIComponent(title)}`)} tide={mangaTide(grid)}
			line={['manga', grid.sources.length ? `from ${grid.sources.map((s) => s.source).join(' and ')}` : ''].filter(Boolean).join(', ')} status={grid.following ? 'Following' : ''}
			sentence={say.sentence} tone={say.tone} small={facts.length ? small : undefined} actions={does} testid="harbor-manga-top"
		/>

		{#if shown}
			<div class="top">
				<h2 class="hb-sect">Chapters</h2>
				{#if groups.length > 1}
					<div class="jump" role="group" aria-label="Which chapters">
						{#each groups as g (g.id)}<button type="button" aria-pressed={g.id === shown.id} onclick={() => (picked = g.id)}>{g.label}{#if g.missing}<i title="{g.missing} missing"></i>{/if}</button>{/each}
					</div>
				{/if}
			</div>
			<div class="hb-deck">
				<ul class="chs" aria-label="Chapters {shown.label}">
					{#each shown.cells as c (c.kind + c.label)}
						<li class:miss={c.kind === 'missing'} class:read={c.reading} class:fresh={c.isNew} title={c.kind === 'missing' ? `Chapter ${c.label} is missing: no site has it yet` : `Chapter ${c.label}, from ${c.source}${c.isNew ? ', new this week' : ''}${c.reading ? ', where you are' : ''}`}>{c.label}</li>
					{/each}
				</ul>
				{#if grid.missing.length || fresh || readingAt !== null}
					<p class="key">
						{#if grid.missing.length}<span><i class="miss"></i>Missing</span>{/if}
						{#if fresh}<span><i class="fresh"></i>New this week</span>{/if}
						{#if readingAt !== null}<span><i class="read"></i>Where you are</span>{/if}
					</p>
				{/if}
			</div>
		{/if}
		{#if grid.missing.length || fillLine(grid)}
			<p class="hush">{fillLine(grid)}{#if grid.missing.length}{' '}{grid.following ? 'Angler looks for the missing ones on every site, four times a day.' : 'Follow it to have Angler look for the missing ones.'}{/if}</p>
		{/if}
	{/if}
</div>

<style>
	.one { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 24px; margin: 34px 0 12px; }
	.top .hb-sect { margin: 0; }
	.jump { display: flex; flex-wrap: wrap; gap: 4px; }
	.jump button { position: relative; min-height: 36px; padding: 0 11px; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); font-variant-numeric: tabular-nums; white-space: nowrap; cursor: pointer; }
	.jump button:hover { color: var(--text); }
	.jump button[aria-pressed='true'] { background: var(--surface-2); color: var(--text); }
	.jump button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.jump i { position: absolute; top: 5px; right: 4px; width: 6px; height: 6px; border-radius: 50%; background: var(--wait); }
	.chs { display: grid; grid-template-columns: repeat(auto-fill, minmax(48px, 1fr)); gap: 6px; margin: 0; padding: 0; list-style: none; }
	.chs li { display: grid; place-items: center; height: 38px; border-radius: var(--r-s); background: var(--surface-2); color: var(--text); font: 400 var(--fs-2)/1 var(--font-ui); font-variant-numeric: tabular-nums; }
	.chs .miss, .key .miss { background: none; box-shadow: inset 0 0 0 1px var(--wait); color: var(--wait-text); }
	.chs .fresh, .key .fresh { background: var(--accent-soft); color: var(--accent-text); }
	.chs .read, .key .read { background: var(--accent-fill); color: var(--accent-ink); font-weight: 500; }
	.key { display: flex; flex-wrap: wrap; gap: 8px 20px; margin: 16px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.key span { display: inline-flex; align-items: center; gap: 8px; }
	.key i { width: 16px; height: 16px; border-radius: var(--r-s); }
	.hush { max-width: 72ch; margin: 12px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.hb-empty p { margin: 14px 0 0; }
	@media (max-width: 767px) {
		.top { margin-top: 24px; }
		.jump { flex-wrap: nowrap; overflow-x: auto; margin-inline: calc(-1 * var(--gutter, 16px)); padding-inline: var(--gutter, 16px); scrollbar-width: none; max-width: 100vw; }
		.jump::-webkit-scrollbar { display: none; }
		.jump button { flex: none; min-height: 44px; }
		.chs { grid-template-columns: repeat(auto-fill, minmax(44px, 1fr)); }
	}
</style>
