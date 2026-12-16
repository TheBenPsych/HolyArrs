<!-- Harbor: one manga in the new look (Ben 2026-11-30). A chapter grid that
     shows where each chapter came from, the gaps a second site filled, the
     chapters still missing, and where Ben is reading in Glowfin. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { gridCells, gridLine, type MangaGrid } from './media.ts';

	let { title }: { title: string } = $props();

	let grid = $state<MangaGrid | null>(null);
	let failed = $state('');
	let reading = $state<{ at: number | null; unit?: string | null; readTo?: number | null } | null>(null);
	let checking = $state(false);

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
		void api.get<{ at: number | null; unit?: string | null; readTo?: number | null }>(`/harbor/media/reading?name=${encodeURIComponent(title)}`).then((r) => (reading = r), () => (reading = null));
	});

	const readingAt = $derived(reading?.unit === 'ch' && reading.at !== null ? reading.at : null);
	const cells = $derived(grid ? gridCells(grid, readingAt) : []);
	const cover = $derived(to(`/api/v1/harbor/manga/shelf-cover?series=${encodeURIComponent(title)}`));

	async function check() {
		checking = true;
		try {
			await api.post('/harbor/manga/check', { title: grid?.title ?? title });
			toasts.push('Checked every site for new and missing chapters.', 'ok');
			await load();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			checking = false;
		}
	}
</script>

<section class="hm-page" data-testid="harbor-manga-grid" style:--hm-c="var(--sea-manga)">
	<nav><a class="hm-link hm-small" href={to('/library?kind=manga')}><Icon name="chevronLeft" size={14} /> Manga</a></nav>
	{#if failed}
		<div class="hm-card"><p class="hm-empty">{failed}</p></div>
	{:else if !grid}
		<p class="hm-note">Reading the shelf…</p>
	{:else}
		<header class="mg-top">
			<div class="mg-cover"><img src={cover} alt="" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} /></div>
			<div class="hm-grow mg-words">
				<h1>{grid.title}</h1>
				<p class="hm-muted">{gridLine(grid)}</p>
				<div class="hm-tools">
					{#if grid.following}<span class="hm-st blue"><i></i>Following{grid.sites.length ? ` on ${grid.sites.join(' and ')}` : ''}</span>{:else}<span class="hm-st grey"><i></i>Not following</span>{/if}
					{#if grid.usual}<span class="hm-st grey"><i></i>New chapters {grid.usual}{grid.next ? `, next about ${new Date(grid.next + 'T12:00:00').toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' })}` : ''}</span>{/if}
					{#if readingAt !== null}<span class="hm-st"><i></i>Reading chapter {readingAt} in Glowfin</span>{:else if reading?.at}<span class="hm-st"><i></i>Reading volume {reading.at} in Glowfin</span>{/if}
				</div>
				{#if grid.following}<div><button type="button" class="hm-btn sm" disabled={checking} onclick={() => void check()}><Icon name="refresh" size={15} />{checking ? 'Checking every site…' : 'Check now'}</button></div>{/if}
			</div>
		</header>

		<div class="hm-box">
			<div class="hm-legend">
				{#each grid.sources as s (s.source)}<span><span class="mg-sw" class:gap={!s.main}></span>{s.source} · {s.chapters}</span>{/each}
				{#if grid.missing.length}<span><span class="mg-sw missing"></span>Missing · {grid.missing.length}</span>{/if}
				{#if readingAt !== null}<span><span class="mg-sw reading"></span>Where you are</span>{/if}
				<span><span class="mg-sw new"></span>New this week</span>
			</div>
			{#if cells.length}
				<div class="hm-chg" role="list" aria-label="Chapters">
					{#each cells as c (c.kind + c.label)}
						<span role="listitem" class={c.kind === 'main' ? '' : c.kind} class:reading={c.reading} class:new={c.isNew} title={c.kind === 'missing' ? `Chapter ${c.label}: not on any site yet` : `Chapter ${c.label} · from ${c.source}`}>{c.label}</span>
					{/each}
				</div>
			{:else}
				<p class="hm-note">{grid.volumes ? `${grid.volumes} ${grid.volumes === 1 ? 'volume' : 'volumes'} on the shelf, no loose chapters.` : 'No chapters on the shelf yet.'}</p>
			{/if}
			{#if grid.missing.length}<p class="hm-note">Missing chapters are looked for on every allowed site{grid.following ? ' each time Harbor checks' : ' once you follow this manga'}. A chapter one site doesn't have is taken from another.</p>{/if}
		</div>
	{/if}
</section>

<style>
	.mg-top { display: flex; gap: 22px; align-items: flex-start; }
	.mg-cover { width: 140px; flex: none; aspect-ratio: 2 / 3; border-radius: var(--r-b); overflow: hidden; background: var(--surface-3); }
	.mg-cover img { width: 100%; height: 100%; object-fit: cover; display: block; }
	.mg-words { display: flex; flex-direction: column; gap: 10px; }
	.mg-words h1 { margin: 0; font: 600 var(--fs-5)/1.15 var(--font-ui); }
	.mg-words p { margin: 0; }
	.mg-sw { width: 14px; height: 14px; border-radius: var(--r-s); background: color-mix(in srgb, var(--ok) 30%, transparent); }
	.mg-sw.gap { background: color-mix(in srgb, var(--sea-manga) 35%, transparent); }
	.mg-sw.missing { background: transparent; border: 1px dashed var(--wait); }
	.mg-sw.reading { background: transparent; outline: 2px solid var(--text); outline-offset: -2px; }
	.mg-sw.new { background: transparent; box-shadow: inset 0 -3px 0 var(--info); }
	@media (max-width: 767px) {
		.mg-cover { width: 96px; }
		.mg-words h1 { font-size: var(--fs-4); }
	}
</style>
