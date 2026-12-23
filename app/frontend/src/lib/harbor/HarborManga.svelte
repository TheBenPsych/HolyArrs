<!-- Harbor: manga sites and files (redesign 4, batch 5). The series themselves
     are the Manga page of the Library and finding a new one is Discover, so
     this page keeps what is left: which sites Harbor asks, the line of
     chapters coming in, the files the librarian (app/backend/harbor/manga)
     left out and why, and how to add files of your own. Nothing here removes
     a downloaded file. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { to } from '#lib/core/paths.ts';
	import { api as client } from '#lib/core/api.ts';
	import HarborMangaSites from './HarborMangaSites.svelte';
	import HarborTide from './HarborTide.svelte';
	import HarborTitle from './HarborTitle.svelte';
	import { leftCount, leftGroups, queueLine, seriesLine, type MangaQueue, type MangaView } from './manga.ts';

	let view = $state<MangaView | null>(null);
	let failed = $state(false);
	let busy = $state(false);
	let line = $state<MangaQueue | null>(null);
	let timer: ReturnType<typeof setTimeout> | undefined;

	/** Manga with something to say: files left out, a folder that would not open, or chapters just shelved. */
	const talk = $derived((view?.series ?? []).filter((s) => s.left_out?.length || s.error || s.added || s.removed));

	onMount(() => {
		client.get<MangaView>('/harbor/manga').then(
			(v) => {
				view = v;
				if (v.on && v.engine) void watchLine();
			},
			() => (failed = true)
		);
		return () => clearTimeout(timer);
	});
	async function tidyNow() {
		busy = true;
		try {
			view = await client.post<MangaView>('/harbor/manga/tidy');
			failed = false;
		} catch {
			failed = true;
		} finally {
			busy = false;
		}
	}
	async function watchLine() {
		clearTimeout(timer);
		try {
			line = await client.get<MangaQueue>('/harbor/manga/queue');
		} catch {
			line = null;
		}
		if (line?.left) timer = setTimeout(watchLine, 15000);
	}
	const when = (iso?: string) => (iso ? new Date(iso).toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' }) : '');
</script>

<section class="ms" data-testid="harbor-manga">
	<HarborTitle title="Manga sites and files" sub="Angler keeps one copy of each chapter, the official one first, and names them in order.">
		{#snippet actions()}{#if view?.on}<button type="button" class="hb-btn" onclick={tidyNow} disabled={busy} data-testid="harbor-manga-tidy"><Icon name="refresh" size={17} />{busy ? 'Tidying…' : 'Tidy now'}</button>{/if}{/snippet}
	</HarborTitle>

	{#if failed}
		<div class="hb-empty"><b>Angler could not read the manga shelf</b>Try again in a minute.</div>
	{:else if !view}
		<p class="hb-empty" aria-busy="true">Looking over the manga shelf…</p>
	{:else if !view.on}
		<div class="hb-empty"><b>Manga is not switched on yet</b>Run Angler's install command on Tower again and this page fills in by itself.</div>
	{:else}
		{#if queueLine(line)}<p class="hb-note" data-testid="harbor-manga-line"><Icon name="download" size={18} /><span>{queueLine(line)}</span></p>{/if}
		{#if view.error}<p class="hb-note bad"><Icon name="alert" size={18} /><span>Angler could not read the engine's folder: {view.error}</span></p>{/if}

		{#if view.engine}<HarborMangaSites engine={view.engine} />
		{:else}<p class="hb-note wait"><Icon name="alert" size={18} /><span>Angler is not connected to the manga engine yet, so it can tidy but not search. Run Angler's install command on Tower again.</span></p>{/if}

		<h2 class="hb-sect">What Angler left out{#if view.tidied}<small>last tidied at {when(view.tidied)}</small>{/if}</h2>
		{#if talk.length}
			<div class="hb-deck">
				{#each talk as s (s.series)}
					<div class="hb-row top">
						<span class="c"><HarborTide src={to(`/api/v1/harbor/manga/shelf-cover?series=${encodeURIComponent(s.series)}`)} name={s.series} width={50} /></span>
						<div class="g">
							<a href={to(`/library/manga/series?title=${encodeURIComponent(s.series)}`)}><b>{s.series}</b></a>
							<small>{seriesLine(s)}</small>
							{#if s.added || s.removed}<small class="here">{#if s.added}{s.added.toLocaleString('en-US')} shelved just now.{/if}{#if s.removed}{' '}{s.removed.toLocaleString('en-US')} replaced by a whole chapter.{/if}</small>{/if}
							{#if s.error}<small class="bad">{s.error}</small>{/if}
							{#if s.left_out?.length}
								<details>
									<summary>{leftCount(s)}</summary>
									{#each leftGroups(s) as g (g.why)}<small><b>{g.why}:</b> {g.names.slice(0, 12).join(', ')}{g.names.length > 12 ? ` and ${g.names.length - 12} more` : ''}</small>{/each}
								</details>
							{/if}
						</div>
					</div>
				{/each}
			</div>
			<p class="hush">These files stay in the engine's own folder. Angler never removes a downloaded file.</p>
		{:else}<p class="hush">Nothing. Every file that came in is on the shelf.</p>{/if}

		<h2 class="hb-sect">Add your own files</h2>
		<p class="hush">On Tower, open the <b>Manga</b> folder in your media folder, then <b>_drop</b>. Make a folder with the name of the series and put the .cbz files in it. Angler shelves them within five minutes and leaves your files where they are.</p>
	{/if}
</section>

<style>
	.ms > :global(.ht) { margin-bottom: 20px; }
	.ms { display: grid; min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.hb-note { margin-bottom: 12px; }
	.hb-row.top { align-items: flex-start; }
	.hb-row .c { cursor: default; }
	.here { color: var(--accent-text); }
	details { margin-top: 4px; }
	details small b { font-size: inherit; }
	summary { width: fit-content; padding-block: 8px; color: var(--accent-text); font: 500 var(--fs-2)/1.2 var(--font-ui); cursor: pointer; border-radius: var(--r-s); }
	summary:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hush { max-width: 72ch; margin: 12px 0 0; color: var(--text-muted); font: 400 var(--fs-3)/1.55 var(--font-ui); }
	.hb-sect + .hush { margin-top: 0; }
	.hush b { color: var(--text); font-weight: 500; }
</style>
