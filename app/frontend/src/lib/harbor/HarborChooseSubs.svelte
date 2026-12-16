<!-- Harbor: Choose subtitles (redesign 3 subtitle manager; Ben 2026-11-30:
     "see the options and pick"). A drawer listing every subtitle the sites
     found for one episode or movie, best match first. Each shows its score,
     why it fits your copy (or does not), whether it is for hard of hearing,
     and its first lines, so it can be checked before it is used. "Keep the
     subtitles you have" is on by default: the new one goes next to the old
     ones, never over them. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { clockAt, filterOptions, langWord, optionFacts, scoreTone, type Choices, type Option, type Preview } from './subtitles.ts';

	let {
		open = $bindable(false),
		fileId,
		heading,
		onpicked
	}: { open?: boolean; fileId: number | null; heading: string; onpicked?: () => void } = $props();

	const KEEP_KEY = 'harbor.subs.keep';
	let keep = $state(true);
	try {
		keep = localStorage.getItem(KEEP_KEY) !== 'off';
	} catch {
		// Private windows: on for this visit.
	}
	function setKeep(v: boolean) {
		keep = v;
		try {
			localStorage.setItem(KEEP_KEY, v ? 'on' : 'off');
		} catch {
			// ignore
		}
	}

	let choices = $state<Choices | null>(null);
	let loading = $state(false);
	let failed = $state('');
	let lang = $state(0);
	let forcedOnly = $state(false);
	let hideHI = $state(false);
	let previews = $state<Record<string, Preview | 'loading' | { error: string }>>({});
	let using = $state('');
	let loadedFor = 0;

	const key = (o: Option) => `${o.site}\u0000${o.key}`;

	async function load(id: number) {
		loading = true;
		failed = '';
		choices = null;
		previews = {};
		lang = 0;
		try {
			choices = await api.post<Choices>('/harbor/subtitles/choices', { file_id: id });
			const w = choices.wants[0];
			forcedOnly = !!w?.want.forced;
			for (const o of (w?.options ?? []).filter((x) => !x.score.refused).slice(0, 3)) void preview(o);
		} catch (e) {
			failed = message(e);
		} finally {
			loading = false;
		}
	}
	$effect(() => {
		if (open && fileId && loadedFor !== fileId) {
			loadedFor = fileId;
			void load(fileId);
		}
		if (!open) loadedFor = 0;
	});

	async function preview(o: Option) {
		if (!fileId || previews[key(o)]) return;
		previews = { ...previews, [key(o)]: 'loading' };
		try {
			const p = await api.post<Preview>('/harbor/subtitles/preview', { file_id: fileId, site: o.site, key: o.key });
			previews = { ...previews, [key(o)]: p };
		} catch (e) {
			previews = { ...previews, [key(o)]: { error: message(e) } };
		}
	}

	async function use(o: Option) {
		if (!fileId || using) return;
		using = key(o);
		try {
			const r = await api.post<{ path: string; making?: boolean }>('/harbor/subtitles/choose', { file_id: fileId, site: o.site, key: o.key, keep });
			toasts.push(r.making ? 'Harbor is making that subtitle. It shows up when it is ready.' : `Harbor saved the ${langWord(o.language)} subtitles from ${o.site}${keep ? ', next to the ones you had' : ''}. It checks their timing against the voices next.`, 'ok');
			open = false;
			onpicked?.();
		} catch (e) {
			toasts.push('Harbor could not use that subtitle.', 'fail', { body: message(e) });
		} finally {
			using = '';
		}
	}

	const want = $derived(choices?.wants[lang] ?? null);
	const shown = $derived(want ? filterOptions(want.options, { forcedOnly, hideHI }) : []);
	const found = $derived(want ? want.options.filter((o) => !o.score.refused).length : 0);
	const intro = $derived.by(() => {
		if (!choices || !want) return '';
		const sites = choices.sites_with_some;
		if (!found) return `No ${langWord(want.want.language)} subtitles found on ${choices.sites_asked.length} ${choices.sites_asked.length === 1 ? 'site' : 'sites'}. Harbor keeps looking every few hours.`;
		return `Found ${found} ${langWord(want.want.language)} ${found === 1 ? 'subtitle' : 'subtitles'} on ${sites} ${sites === 1 ? 'site' : 'sites'}. Best match first. Each shows its first lines so you can check it before using it.`;
	});
</script>

<Sheet bind:open title="Choose subtitles" description={heading} placement="right" size="lg">
	<div class="cs" data-testid="harbor-choose-subs">
		{#if loading}
			<p class="cs-wait"><span class="spin" aria-hidden="true"></span>Asking every subtitle site… this takes a few seconds.</p>
		{:else if failed}
			<div class="cs-wait"><p>Harbor could not ask the subtitle sites: {failed}</p><button type="button" class="btn" onclick={() => fileId && void load(fileId)}>Try again</button></div>
		{:else if choices}
			{#if choices.watch_only}
				<p class="cs-note"><Icon name="eye" size={15} />Harbor is only watching your media folder for now, so you can look at every option, but saving one waits for the switch-over.</p>
			{/if}
			<p class="cs-intro">{intro}</p>
			<div class="cs-chips" role="group" aria-label="Which subtitles">
				{#each choices.wants as w, i (i)}
					<button type="button" class="chip" class:on={lang === i} onclick={() => ((lang = i), (forcedOnly = !!w.want.forced))}>{langWord(w.want.language)}{w.want.forced ? ' forced' : ''}</button>
				{/each}
				<button type="button" class="chip" class:on={forcedOnly} aria-pressed={forcedOnly} onclick={() => (forcedOnly = !forcedOnly)}>Forced only</button>
				<button type="button" class="chip" class:on={hideHI} aria-pressed={hideHI} onclick={() => (hideHI = !hideHI)}>Hide hard of hearing</button>
			</div>

			{#each shown as o (key(o))}
				{@const tone = scoreTone(o, choices.pass_mark)}
				{@const p = previews[key(o)]}
				<article class="opt" class:pick={o.pick} data-testid="harbor-sub-option">
					<div class="opt-h">
						<b class="score {tone}">{o.score.refused ? '–' : o.score.total}</b>
						<b class="site">{o.site}</b>
						{#if o.pick}<span class="tag">Harbor would pick this</span>{/if}
						<span class="grow"></span>
						{#if !o.score.refused}
							<button type="button" class="btn sm" class:primary={o.pick} disabled={!!using || choices.watch_only} onclick={() => void use(o)}>
								{using === key(o) ? 'Saving…' : o.passes ? 'Use this' : 'Use anyway'}
							</button>
						{/if}
					</div>
					<p class="why {o.tone}">{o.why}</p>
					{#if p && typeof p === 'object' && 'fit' in p && p.fit}<p class="why bad">{p.fit}</p>{/if}
					<p class="facts">{#each optionFacts(o) as f (f)}<span>{f}</span>{/each}</p>
					{#if !o.score.refused}
						{#if p === 'loading'}
							<div class="lines muted">Reading its first lines…</div>
						{:else if p && 'lines' in p}
							<div class="lines">
								{#each p.lines as l, i (i)}<div><time>{clockAt(l.at_ms)}</time><span>{l.text}</span></div>{/each}
								{#if !p.lines.length}<div class="muted">It has no lines to show.</div>{/if}
							</div>
						{:else if p && 'error' in p}
							<div class="lines muted">Could not read its first lines: {p.error}</div>
						{:else}
							<button type="button" class="btn sm ghost" onclick={() => void preview(o)}>Show its first lines</button>
						{/if}
					{/if}
				</article>
			{/each}
			{#if found && !shown.length}<p class="cs-wait">None of these fit the filters above.</p>{/if}

			<label class="keep">
				<span><b>Keep the subtitles you have</b><small>The new one is added next to them, never over them. You can remove the old one later; removed ones wait 7 days before they are gone.</small></span>
				<input type="checkbox" role="switch" checked={keep} onchange={(e) => setKeep(e.currentTarget.checked)} />
			</label>
		{/if}
	</div>
</Sheet>

<style>
	.cs { display: grid; gap: 14px; font: 400 var(--fs-2)/1.45 var(--font-ui); color: var(--text); }
	.cs-intro { margin: 0; color: var(--text-muted); }
	.cs-note { margin: 0; display: flex; gap: 8px; align-items: flex-start; padding: 10px 12px; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-subtitles) 12%, transparent); color: var(--text); font-size: var(--fs-2); }
	.cs-wait { display: grid; gap: 10px; justify-items: start; color: var(--text-muted); margin: 18px 0; }
	.cs-chips { display: flex; gap: 8px; flex-wrap: wrap; }
	.chip { height: 36px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.chip.on { border-color: var(--accent); background: var(--accent-soft); }
	.opt { display: grid; gap: 8px; padding: 14px 16px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); }
	.opt.pick { border-color: var(--accent); }
	.opt-h { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
	.grow { flex: 1; }
	.score { min-width: 32px; height: 26px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-s); font: 600 var(--fs-2)/1 var(--font-ui); }
	.score.good { background: color-mix(in srgb, var(--sea-shows) 20%, transparent); color: var(--sea-shows); }
	.score.ok { background: color-mix(in srgb, var(--sea-missing) 20%, transparent); color: var(--sea-missing); }
	.score.bad { background: color-mix(in srgb, var(--harbor-red) 20%, transparent); color: var(--harbor-red); }
	.site { font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.tag { padding: 4px 8px; border-radius: var(--r-s); background: var(--accent-soft); color: var(--accent-text); font: 500 var(--fs-1)/1 var(--font-ui); }
	.why { margin: 0; font-size: var(--fs-3); }
	.why.good { color: var(--accent-text); }
	.why.bad { color: var(--harbor-red); }
	.facts { margin: 0; display: flex; gap: 14px; flex-wrap: wrap; color: var(--text-muted); font-size: var(--fs-2); }
	.lines { display: grid; gap: 4px; padding: 10px 12px; border-radius: var(--r-b); background: #060b12; font-size: var(--fs-2); }
	.lines div { display: flex; gap: 10px; }
	.lines time { color: var(--text-faint); font-size: var(--fs-1); font-variant-numeric: tabular-nums; padding-top: 2px; }
	.muted { color: var(--text-muted); }
	.keep { display: flex; gap: 16px; align-items: center; padding: 14px 16px; border: 1px solid var(--line); border-radius: var(--r-c); cursor: pointer; }
	.keep span { display: grid; gap: 3px; flex: 1; }
	.keep small { color: var(--text-muted); font-size: var(--fs-2); }
	.keep input { width: 42px; height: 24px; accent-color: var(--accent); }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 36px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; white-space: nowrap; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn.ghost { justify-self: start; }
	.btn:focus-visible, .chip:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.spin { display: inline-block; width: 14px; height: 14px; margin-right: 8px; border: 2px solid var(--line-strong); border-top-color: var(--accent); border-radius: 50%; animation: spin 0.8s linear infinite; vertical-align: -2px; }
	@keyframes spin { to { transform: rotate(360deg); } }
	@media (prefers-reduced-motion: reduce) { .spin { animation: none; } }
</style>
