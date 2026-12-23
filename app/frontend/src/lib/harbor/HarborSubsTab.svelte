<!-- Harbor: the Subtitles tab on every show and movie (redesign 3 subtitle
     manager; redrawn in redesign 4, batch 4). One line per episode in words:
     which languages it has and where they came from. An episode without the
     one it wants says so in amber and gets Get it for me and Choose subtitles;
     the rest keep those behind the three dots. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { SubtitleRow } from '#lib/subtitles/index.ts';
	import HarborChooseSubs from './HarborChooseSubs.svelte';
	import HarborTimingFix from './HarborTimingFix.svelte';
	import { bySeason, chipKind, chipWord, epCode, hasWords, haveFirst, lacksWords, langWord, sourceWords, tabSentence, type TabAnswer, type TabFile } from './subtitles.ts';

	let { titleId, name, movie }: { titleId: number; name: string; movie: boolean } = $props();

	let data = $state<TabAnswer | null>(null);
	let failed = $state('');
	let season = $state<number | null>(null);
	let busy = $state(new Set<number>());
	let gettingAll = $state(false);

	async function load() {
		try {
			data = await api.get<TabAnswer>(`/harbor/subtitles/title/${titleId}`);
			failed = '';
			if (season === null || !groups.some((g) => g.season === season)) {
				const first = groups.find((g) => g.season !== 0) ?? groups[0];
				season = first?.season ?? null;
			}
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	const groups = $derived(bySeason(data?.files ?? []));
	const group = $derived(groups.find((g) => g.season === season) ?? groups[0]);
	const missingFiles = $derived((data?.files ?? []).filter((f) => f.missing.length));

	async function getIt(f: TabFile) {
		busy = new Set([...busy, f.file_id]);
		try {
			await api.post('/subtitles/search', { file_id: f.file_id });
			toasts.push(`Angler is looking for subtitles for ${movie ? name : `${epCode(f)} ${f.name}`.trim()}.`, 'info');
		} catch (e) {
			toasts.push('Angler could not start looking.', 'fail', { body: message(e) });
		} finally {
			const n = new Set(busy);
			n.delete(f.file_id);
			busy = n;
		}
	}
	async function getAll() {
		gettingAll = true;
		try {
			await api.post('/subtitles/search', { title_id: titleId });
			toasts.push(`Angler is looking for every missing subtitle of ${name}.`, 'info');
		} catch (e) {
			toasts.push('Angler could not start looking.', 'fail', { body: message(e) });
		} finally {
			gettingAll = false;
		}
	}

	// The drawers.
	let chooseOpen = $state(false);
	let chooseFile = $state<number | null>(null);
	let chooseHeading = $state('');
	let timingOpen = $state(false);
	let timingSub = $state<SubtitleRow | null>(null);
	let timingHeading = $state('');
	const fileHeading = (f: TabFile, lang?: string) =>
		[name, movie ? f.version || '' : `Season ${f.season}, Episode ${f.episode}`, lang ? langWord(lang) : ''].filter(Boolean).join(', ');
	function choose(f: TabFile) {
		chooseFile = f.file_id;
		chooseHeading = fileHeading(f, f.missing[0]?.language ?? f.wants[0]?.language);
		chooseOpen = true;
	}
	function timing(f: TabFile, s: SubtitleRow) {
		timingSub = s;
		timingHeading = fileHeading(f, s.language);
		timingOpen = true;
	}
	async function remove(s: SubtitleRow) {
		try {
			await api.post(`/subtitles/${s.ID}/turn-down`, { reason: 'removed by hand' });
			toasts.push('Removed. It waits 7 days before it is gone, and Angler never fetches it again.', 'ok');
			await load();
		} catch (e) {
			toasts.push('Angler could not remove it.', 'fail', { body: message(e) });
		}
	}
	function moreItems(f: TabFile): MenuItem[] {
		const items: MenuItem[] = [{ label: 'Choose subtitles', icon: 'subtitle', onselect: () => choose(f) }];
		for (const s of f.subtitles.filter((x) => chipKind(x) === 'harbor')) {
			items.push({ label: `Fix the timing (${chipWord(s)})`, icon: 'clock', onselect: () => timing(f, s) });
			if (s.site) items.push({ label: `Remove ${chipWord(s)} from ${s.site}`, icon: 'trash', onselect: () => void remove(s) });
		}
		return items;
	}
	const seasonWord = (s: number | null) => (s === null ? 'Movie' : s === 0 ? 'Specials' : `Season ${s}`);
	// The line under an episode: what it has and from where, or that nothing was found.
	const under = (f: TabFile) => [hasWords(f), sourceWords(f)].filter(Boolean).map((x, i) => (i ? x.charAt(0).toLowerCase() + x.slice(1) : x)).join(', ');
	const reports = $derived(data?.reports ?? []);
</script>

<section class="st" data-testid="harbor-subs-tab">
	{#if failed && !data}
		<div class="hb-empty"><b>Angler could not load the subtitles</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
	{:else if data}
		<div class="top">
			<p>{tabSentence(data.files, movie)}</p>
			{#if missingFiles.length > 1}
				<button type="button" class="hb-btn y" disabled={gettingAll} onclick={() => void getAll()}><Icon name="search" size={17} />{gettingAll ? 'Starting…' : 'Get the missing ones'}</button>
			{/if}
		</div>
		{#if data.watch_only}
			<p class="hb-note"><Icon name="eye" size={17} /><span>Angler is only watching your media folder for now. It shows what is here and can look for options, but it saves nothing until the switch-over.</span></p>
		{/if}
		{#each reports as r, i (i)}
			<p class="hb-note wait"><Icon name="alert" size={17} /><span>{epCode(r)} {r.why}</span></p>
		{/each}

		{#if group}
			{#if groups.length > 1}
				<div class="hb-seg seasons" role="group" aria-label="Season">
					{#each groups as g (g.season)}<button type="button" aria-pressed={g === group} onclick={() => (season = g.season)}>{seasonWord(g.season)}</button>{/each}
				</div>
			{/if}
			<div class="hb-deck">
				{#if !movie}{@const h = haveFirst(group.files)}<div class="hb-dh"><h2>{seasonWord(group.season)}</h2><span>{h.have} of {h.of} with {langWord(h.lang)}</span></div>{/if}
				<div role="list" aria-label="Subtitles">
					{#each group.files as f (f.file_id)}
						<div class="hb-row" class:ask={f.missing.length} role="listitem" data-testid="harbor-subs-row">
							{#if !movie}<span class="num">{f.episode ?? ''}</span>{/if}
							<div class="g">
								<b>{movie ? f.version || 'Main copy' : f.name || epCode(f)}</b>
								{#if f.missing.length}<small class="lacks">{lacksWords(f)}</small>{/if}
								<small>{under(f)}</small>
							</div>
							<div class="hb-acts">
								{#if f.missing.length}
									<button type="button" class="hb-btn" disabled={busy.has(f.file_id)} onclick={() => void getIt(f)}>{busy.has(f.file_id) ? 'Looking…' : 'Get it for me'}</button>
									<button type="button" class="hb-btn" onclick={() => choose(f)}>Choose subtitles</button>
								{:else}
									<span class="hb-menu dots"><Menu label="More for {f.name || name}" items={moreItems(f)} width={260} /></span>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}
	{:else}
		<div class="hb-empty">Reading…</div>
	{/if}
</section>

<HarborChooseSubs bind:open={chooseOpen} fileId={chooseFile} heading={chooseHeading} onpicked={() => void load()} />
<HarborTimingFix bind:open={timingOpen} subtitleId={timingSub?.ID ?? null} heading={timingHeading} hasOld={!!timingSub?.sync?.from_subtitle_id} watchOnly={!!data?.watch_only}
	ondone={() => void load()} onfindother={() => { const f = data?.files.find((x) => x.file_id === timingSub?.file_id); if (f) choose(f); }} />

<style>
	.st { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; color: var(--text); font-family: var(--font-ui); }
	.top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px; min-height: 42px; }
	.top p { flex: 1 1 260px; max-width: 72ch; margin: 0; font: 400 var(--fs-3)/1.5 var(--font-ui); }
	.seasons { width: fit-content; max-width: 100%; overflow-x: auto; scrollbar-width: none; }
	.seasons button { min-width: 92px; }
	.hb-dh span { color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	.num { flex: none; width: 26px; color: var(--text-muted); font: 400 var(--fs-3)/1.3 var(--font-ui); font-variant-numeric: tabular-nums; }
	.lacks { color: var(--wait-text); }
	@media (max-width: 767px) {
		.top .hb-btn { width: 100%; }
		.hb-row.ask .hb-acts { padding-inline-start: 41px; }
	}
</style>
