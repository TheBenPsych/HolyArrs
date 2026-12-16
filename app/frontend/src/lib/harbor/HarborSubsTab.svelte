<!-- Harbor: the Subtitles tab on every show and movie (redesign 3 subtitle
     manager; Ben 2026-11-30). One line per episode with small marks for the
     subtitles it has: green came with the video, gold Harbor added it,
     dashed means missing. Missing ones get Get it for me and Choose
     subtitles, like the rest of Harbor; the rest keep those in "...". -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { SubtitleRow } from '#lib/subtitles/index.ts';
	import HarborGlyph from './HarborGlyph.svelte';
	import HarborChooseSubs from './HarborChooseSubs.svelte';
	import HarborTimingFix from './HarborTimingFix.svelte';
	import { bySeason, chipKind, chipWord, epCode, haveFirst, langWord, sourceWords, tabSentence, type TabAnswer, type TabFile } from './subtitles.ts';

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
			toasts.push(`Harbor is looking for subtitles for ${movie ? name : `${epCode(f)} ${f.name}`.trim()}.`, 'info');
		} catch (e) {
			toasts.push('Harbor could not start looking.', 'fail', { body: message(e) });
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
			toasts.push(`Harbor is looking for every missing subtitle of ${name}.`, 'info');
		} catch (e) {
			toasts.push('Harbor could not start looking.', 'fail', { body: message(e) });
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
		[name, movie ? f.version || '' : `Season ${f.season}, Episode ${f.episode}`, lang ? langWord(lang) : ''].filter(Boolean).join(' · ');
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
			toasts.push('Removed. It waits 7 days before it is gone, and Harbor never fetches it again.', 'ok');
			await load();
		} catch (e) {
			toasts.push('Harbor could not remove it.', 'fail', { body: message(e) });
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
	const reports = $derived(data?.reports ?? []);
</script>

<section class="st" data-testid="harbor-subs-tab">
	{#if failed && !data}
		<div class="st-empty"><p>Harbor could not load the subtitles: {failed}</p><button type="button" class="btn" onclick={() => void load()}>Try again</button></div>
	{:else if data}
		<div class="st-top">
			<p>{tabSentence(data.files, movie)}</p>
			{#if missingFiles.length}
				<button type="button" class="btn primary" disabled={gettingAll} onclick={() => void getAll()}><HarborGlyph name="wand" size={16} />{gettingAll ? 'Starting…' : 'Get missing subtitles'}</button>
			{/if}
		</div>
		{#if data.watch_only}
			<p class="st-note"><Icon name="eye" size={15} />Harbor is only watching your media folder for now. It shows what is here and can look for options, but it saves nothing until the switch-over.</p>
		{/if}
		{#each reports as r, i (i)}
			<p class="st-note warn"><Icon name="alert" size={15} />{epCode(r)} {r.why}</p>
		{/each}

		{#if group}
			<div class="card">
				<div class="card-h">
					<span class="ic" aria-hidden="true"><Icon name="subtitle" size={16} /></span>
					<b>{seasonWord(group.season)}</b>
					{#if !movie}{@const h = haveFirst(group.files)}<span class="muted">{h.have} of {h.of} with {langWord(h.lang)}</span>{/if}
					<span class="grow"></span>
					{#each groups.filter((g) => g !== group) as g (g.season)}
						<button type="button" class="link" onclick={() => (season = g.season)}>{seasonWord(g.season)}</button>
					{/each}
				</div>
				<div class="tbl" role="table" aria-label="Subtitles">
					<div class="tr th" role="row">
						<span role="columnheader">{movie ? '' : '#'}</span><span role="columnheader">{movie ? 'Copy' : 'Episode'}</span><span role="columnheader">Subtitles</span><span role="columnheader" class="c-from">Where they came from</span><span role="columnheader"></span>
					</div>
					{#each group.files as f (f.file_id)}
						<div class="tr" class:needs={f.missing.length} role="row" data-testid="harbor-subs-row">
							<span class="c-num" role="cell">{movie ? '' : (f.episode ?? '')}</span>
							<span class="c-name" role="cell">{movie ? f.version || 'Main copy' : f.name || epCode(f)}</span>
							<span class="c-chips" role="cell">
								{#each f.subtitles as s (s.ID)}<span class="mark {chipKind(s)}" title={s.site ? `From ${s.site}` : s.place === 'built_in' ? 'Inside the video' : 'Next to the video'}><Icon name="subtitle" size={12} />{chipWord(s)}</span>{/each}
								{#each f.missing as m (m.ID)}<span class="mark missing" title="Missing"><Icon name="subtitle" size={12} />{chipWord(m)}</span>{/each}
							</span>
							<span class="c-from" role="cell">{sourceWords(f)}</span>
							<span class="c-acts" role="cell">
								{#if f.missing.length}
									<button type="button" class="btn sm" disabled={busy.has(f.file_id)} onclick={() => void getIt(f)}><HarborGlyph name="wand" size={15} />{busy.has(f.file_id) ? 'Looking…' : 'Get it for me'}</button>
									<button type="button" class="btn sm" onclick={() => choose(f)}><HarborGlyph name="hand" size={15} />Choose subtitles</button>
								{:else}
									<Menu label="More for {f.name || name}" items={moreItems(f)} width={260} />
								{/if}
							</span>
						</div>
					{/each}
				</div>
			</div>
			<div class="legend">
				<span class="mark inside"><Icon name="subtitle" size={12} />EN</span><span>came with the video</span>
				<span class="mark harbor"><Icon name="subtitle" size={12} />EN</span><span>Harbor added it</span>
				<span class="mark missing"><Icon name="subtitle" size={12} />EN</span><span>missing</span>
			</div>
		{/if}
	{:else}
		<p class="st-empty muted">Loading subtitles…</p>
	{/if}
</section>

<HarborChooseSubs bind:open={chooseOpen} fileId={chooseFile} heading={chooseHeading} onpicked={() => void load()} />
<HarborTimingFix bind:open={timingOpen} subtitleId={timingSub?.ID ?? null} heading={timingHeading} hasOld={!!timingSub?.sync?.from_subtitle_id} watchOnly={!!data?.watch_only}
	ondone={() => void load()} onfindother={() => { const f = data?.files.find((x) => x.file_id === timingSub?.file_id); if (f) choose(f); }} />

<style>
	.st { display: grid; gap: 14px; min-width: 0; font: 400 var(--fs-2)/1.4 var(--font-ui); color: var(--text); }
	.st-top { display: flex; gap: 16px; align-items: center; flex-wrap: wrap; }
	.st-top p { margin: 0; flex: 1; min-width: 240px; font-size: var(--fs-3); color: var(--text); }
	.st-note { margin: 0; display: flex; gap: 8px; align-items: flex-start; padding: 10px 12px; border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); font-size: var(--fs-2); }
	.st-note.warn { background: color-mix(in srgb, var(--sea-subtitles) 14%, transparent); color: var(--text); }
	.st-empty { display: grid; gap: 10px; justify-items: start; color: var(--text-muted); }
	.card { border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); overflow: hidden; }
	.card-h { display: flex; align-items: center; gap: 10px; padding: 12px 18px; border-bottom: 1px solid var(--line); flex-wrap: wrap; }
	.card-h b { font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.ic { width: 30px; height: 30px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-subtitles) 16%, transparent); color: var(--sea-subtitles); }
	.muted { color: var(--text-muted); }
	.grow { flex: 1; }
	.link { border: 0; background: none; color: var(--accent-text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; padding: 4px; }
	.tr { display: grid; grid-template-columns: 34px minmax(140px, 1.2fr) minmax(150px, 1fr) minmax(160px, 1.3fr) auto; gap: 14px; align-items: center; min-height: 58px; padding: 6px 18px; border-top: 1px solid var(--line); }
	.tr.th { min-height: 40px; border-top: 0; color: var(--text-faint); font-size: var(--fs-2); }
	.tr.needs { background: color-mix(in srgb, var(--surface-2) 60%, transparent); }
	.c-num { color: var(--text-muted); }
	.c-name { font-weight: 500; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.c-chips { display: flex; gap: 6px; flex-wrap: wrap; }
	.c-from { color: var(--text-muted); min-width: 0; }
	.c-acts { display: flex; gap: 6px; justify-content: flex-end; }
	.mark { display: inline-flex; align-items: center; gap: 5px; height: 26px; padding: 0 8px; border-radius: var(--r-s); font: 500 var(--fs-1)/1 var(--font-ui); white-space: nowrap; }
	.mark.inside { background: color-mix(in srgb, var(--sea-shows) 16%, transparent); color: var(--sea-shows); }
	.mark.harbor { background: color-mix(in srgb, var(--sea-subtitles) 18%, transparent); color: var(--sea-subtitles); }
	.mark.missing { border: 1.5px dashed var(--sea-subtitles); color: var(--sea-subtitles); background: transparent; }
	.legend { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; color: var(--text-muted); font-size: var(--fs-2); }
	.legend span:not(.mark) { margin-right: 10px; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; white-space: nowrap; }
	.btn.sm { height: 36px; padding: 0 12px; background: transparent; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn:focus-visible, .link:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 900px) {
		.tr { grid-template-columns: minmax(0, 1fr) auto; row-gap: 6px; padding: 10px 14px; }
		.tr.th, .c-num, .c-from { display: none; }
		.c-name, .c-chips { grid-column: 1; }
		.c-acts { grid-column: 2; grid-row: 1 / span 2; }
		.c-acts .btn.sm { width: 38px; padding: 0; justify-content: center; font-size: 0; gap: 0; }
	}
</style>
