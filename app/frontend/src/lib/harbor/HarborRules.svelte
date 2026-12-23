<!-- The everyday rules Harbor follows, written out as sentences, a tab on the
     Tower page (redesign 4, batch 6; it was part of HarborTower.svelte).
     Press an underlined word to change it. At the end: find a setting by the
     name it had in the old apps. -->
<script lang="ts">
	import './harbor-tower.css';
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { PickRulesView } from '#lib/core/types.ts';
	import type { DownloaderSettings } from '#lib/downloads/index.ts';
	import type { FileRules, GateDefaults, TitleDefaults } from '#lib/mediafiles/index.ts';
	import { langName, type Language, type SubtitleSettings } from '#lib/subtitles/index.ts';
	import HarborTitle from './HarborTitle.svelte';
	import { findOldName, ruleBlocks, type RuleKey, type RuleWord } from './tower.ts';

	const canAct = $derived(session.can('settings') && !session.kid);

	let rulesIn = $state<{ rules?: PickRulesView[]; defaults?: TitleDefaults; gate?: GateDefaults; subtitles?: SubtitleSettings; music?: { album_choice: string }; downloaders?: DownloaderSettings; files?: FileRules } | null>(null);
	let langs = $state<Language[]>([]);
	const blocks = $derived(rulesIn ? ruleBlocks({ ...rulesIn, langName: (c) => langName(c, langs) }) : []);
	async function loadRules() {
		const get = <T,>(path: string) => api.get<T>(path).catch(() => undefined);
		const [rules, defaults, gate, subtitles, music, downloaders, files, l] = await Promise.all([
			get<{ pick_rules: PickRulesView[] }>('/pick-rules'),
			get<TitleDefaults>('/settings/title-defaults'),
			get<GateDefaults>('/settings/release-gate'),
			get<SubtitleSettings>('/settings/subtitles'),
			get<{ album_choice: string }>('/settings/music'),
			get<DownloaderSettings>('/settings/downloaders'),
			get<FileRules>('/settings/files'),
			get<{ languages: Language[] }>('/subtitles/languages')
		]);
		langs = l?.languages ?? [];
		rulesIn = { rules: rules?.pick_rules, defaults, gate, subtitles, music, downloaders, files };
	}

	/** The word being changed right now, by its key. */
	let editing = $state<RuleKey | null>(null);
	let draft = $state('');
	let saving = $state(false);
	function startEdit(w: RuleWord) {
		const e = w.edit;
		if (!e || saving) return;
		if (e.kind === 'toggle') return void save(e.key, !e.on);
		editing = e.key;
		draft = String(e.value);
	}
	async function save(key: RuleKey, v: boolean | number | string) {
		const r = rulesIn;
		if (!r || saving) return;
		saving = true;
		try {
			if ((key === 'movieRules' || key === 'showRules') && r.defaults) {
				const k = key === 'movieRules' ? 'movie' : 'show';
				r.defaults = await api.put<TitleDefaults>('/settings/title-defaults', { ...r.defaults, [k]: { ...r.defaults[k], pick_rules_id: Number(v) } });
			} else if ((key === 'gate' || key === 'gateDays') && r.gate) {
				r.gate = await api.put<GateDefaults>('/settings/release-gate', { ...r.gate, ...(key === 'gate' ? { release_gate: String(v) } : { gate_delay_days: Number(v) }) });
			} else if (key === 'binDays' && r.files) {
				r.files = await api.put<FileRules>('/settings/files', { ...r.files, holding_days: Number(v) });
			} else if (r.downloaders) {
				const field = key === 'dangerous' ? 'fail_dangerous' : key === 'removeFailed' ? 'remove_failed' : key === 'stuckHours' ? 'stalled_after_hours' : 'stalled_act_hours';
				r.downloaders = await api.put<DownloaderSettings>('/settings/downloaders', { ...r.downloaders, [field]: typeof v === 'boolean' ? v : Number(v) });
			}
			rulesIn = { ...r };
			toasts.push('Rule saved', 'ok');
			editing = null;
		} catch (e) {
			toasts.push('Could not save that rule', 'fail', { body: message(e) });
		} finally {
			saving = false;
		}
	}
	function saveNumber(w: RuleWord) {
		const e = w.edit;
		if (e?.kind !== 'number') return;
		const n = Number(draft);
		if (!Number.isFinite(n) || n < e.min || n > e.max) return void toasts.push(`Pick a number from ${e.min} to ${e.max}`, 'fail');
		if (n === e.value) return void (editing = null);
		void save(e.key, n);
	}

	let oldQuery = $state('');
	const oldHits = $derived(findOldName(oldQuery));

	onMount(() => void loadRules());

	// A full stop or comma stays with the word before it, so it never starts a line.
	const ENDS = /^[.,]/;
	const endOf = (next: unknown) => (typeof next === 'string' && ENDS.test(next) ? next[0] : '');
</script>

<section class="tw" aria-label="Rules" data-testid="harbor-rules">
	<HarborTitle title="The rules Angler follows" sub="{canAct ? 'Press an underlined word to change it.' : 'Underlined words are the settings.'} A dashed line means that rule is off." />

	{#if !rulesIn}
		<p class="hb-empty" aria-busy="true">Reading the rules…</p>
	{:else if !blocks.length}
		<p class="hb-empty">Only people who look after Angler's settings can read the rules.</p>
	{:else}
		<div class="hb-deck rules">
			{#each blocks as b (b.id)}
				<article data-testid="tower-rule">
					<h2>{b.title}</h2>
					<div>
						<p class="says">
							{#each b.parts as p, i (i)}
									{#if typeof p === 'string'}{typeof b.parts[i - 1] === 'object' && ENDS.test(p) ? p.slice(1) : p}
									{:else if !canAct}<span class="word" class:off={p.off}>{p.word}</span>{endOf(b.parts[i + 1])}
									{:else if p.edit && editing === p.edit.key}
										{#if p.edit.kind === 'choice'}
											<select class="pick" aria-label="Change {p.word}" bind:value={draft} disabled={saving} onchange={() => p.edit && draft !== String((p.edit as { value: string }).value) && save(p.edit.key, draft)} onblur={() => !saving && (editing = null)}>
												{#each p.edit.options as [v, label] (v)}<option value={v}>{label}</option>{/each}
											</select>
										{:else if p.edit.kind === 'number'}
											<span class="num">
												<!-- svelte-ignore a11y_autofocus -->
												<input type="number" aria-label="Change {p.word}" min={p.edit.min} max={p.edit.max} bind:value={draft} disabled={saving} autofocus onkeydown={(e) => (e.key === 'Enter' ? saveNumber(p) : e.key === 'Escape' ? (editing = null) : null)} />
												{p.edit.unit}
												<button type="button" class="hb-btn y" onclick={() => saveNumber(p)} disabled={saving}>Save</button>
												<button type="button" class="hb-btn q" onclick={() => (editing = null)}>Cancel</button>
											</span>
										{/if}
									{endOf(b.parts[i + 1])}
									{:else if p.edit}<span class="glue"><button type="button" class="word" class:off={p.off} onclick={() => startEdit(p)} disabled={saving}>{p.word}</button>{endOf(b.parts[i + 1])}</span>
									{:else}<a class="word" class:off={p.off} href={to(p.href)}>{p.word}</a>{endOf(b.parts[i + 1])}{/if}
								{/each}
						</p>
						{#if canAct}<a class="more" href={to(b.more)}>More for {b.title.toLowerCase()}</a>{/if}
					</div>
				</article>
			{/each}
		</div>
	{/if}

	<section>
		<h2 class="hb-sect">Coming from the old apps?</h2>
		<label class="hb-find old"><Icon name="search" size={18} /><input type="search" aria-label="Find a setting by its old name" placeholder="Its old name, like “delay profile”" bind:value={oldQuery} autocomplete="off" /></label>
		{#if oldQuery.trim()}
			{#if oldHits.length}
				<ul class="olds">
					{#each oldHits as o (o.old)}<li><span>{o.old} is now</span> <a href={to(o.href)}>{o.now}</a></li>{/each}
				</ul>
			{:else}<p class="hb-empty">Nothing by that name. Try one word, or look in <a href={to('/settings')}>Settings</a>.</p>{/if}
		{/if}
	</section>
</section>

<style>
	.rules { padding-block: 4px; }
	article { display: grid; grid-template-columns: 180px minmax(0, 1fr); gap: 8px 28px; padding: 22px 0; }
	article + article { border-top: 1px solid var(--line); }
	h2 { margin: 0; font: 500 var(--fs-3)/1.8 var(--font-ui); }
	.says { max-width: 68ch; margin: 0; font: 400 var(--fs-4)/1.75 var(--font-ui); text-wrap: pretty; }
	.word { display: inline; padding: 0; border: 0; background: none; color: var(--accent-text); font: inherit; font-weight: 500; text-align: start; text-decoration: underline; text-decoration-thickness: 1.5px; text-underline-offset: 5px; cursor: pointer; }
	.glue { white-space: nowrap; }
	.glue .word { white-space: normal; }
	span.word { color: var(--text); cursor: default; }
	.word.off { color: var(--text-muted); text-decoration-style: dashed; }
	.word:hover:not(span) { text-decoration-thickness: 3px; }
	.word:focus-visible, .more:focus-visible { outline: none; border-radius: var(--r-s); box-shadow: var(--focus-ring); }
	:is(.pick, .num input) { min-height: 40px; padding: 0 12px; border: 0; border-radius: var(--r-b); background: var(--surface-3); color: var(--text); font: 500 var(--fs-3)/1.2 var(--font-ui); }
	:is(.pick, .num input):focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.num { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 8px; font-size: var(--fs-3); }
	.num input { width: 84px; }
	.more { display: inline-block; margin-top: 8px; color: var(--text-muted); font: 400 var(--fs-2)/1.6 var(--font-ui); text-underline-offset: 3px; }
	.more:hover { color: var(--text); }
	.hb-sect { margin: 14px 0 12px; }
	.old { width: min(420px, 100%); }
	.olds { display: grid; gap: 8px; margin: 14px 0 0; padding: 0; list-style: none; font: 400 var(--fs-3)/1.4 var(--font-ui); color: var(--text-muted); }
	.olds a, .hb-empty a { color: var(--accent-text); }
	@media (max-width: 767px) {
		article { grid-template-columns: minmax(0, 1fr); padding: 16px 0; }
		.says { font-size: var(--fs-3); }
	}
</style>
