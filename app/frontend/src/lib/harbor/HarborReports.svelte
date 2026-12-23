<!-- Reported problems (Angler): what somebody said is wrong with a title, open
     ones first. Better copy looks for another one; Mark fixed can carry a few
     words the person will read. People who do not look after the Library see
     only their own reports. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { refreshInbox } from '#lib/core/inbox.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { SearchView } from '#lib/core/types.ts';
	import { factsLine, fixReport, kindIcon, listReports, quickReplies, reopenReport, reportHref, searchBody, sortReports, whoName, type ReportView } from '#lib/requests/index.ts';
	import HarborTide from './HarborTide.svelte';
	import { endedWords, reportsTitle } from './requests.ts';
	import { ago } from './today.ts';

	const manager = $derived(session.can('manage_library'));
	let reports = $state.raw<ReportView[] | null>(null);
	let failed = $state('');
	let now = $state(new Date());
	const fixed = $derived(page.url.searchParams.get('show') === 'fixed');
	const open = $derived(sortReports((reports ?? []).filter((r) => r.state === 'open')));
	const done = $derived(sortReports((reports ?? []).filter((r) => r.state !== 'open')));
	const list = $derived(fixed ? done : open);

	async function load() {
		try {
			reports = (await listReports('all', { limit: 200 })).reports;
			failed = '';
		} catch (e) {
			failed = message(e);
		}
		now = new Date();
	}

	// ---------- Better copy ----------
	const searching = new SvelteSet<number>();
	/** Searches started here: only those say how they ended. */
	const mine = new Set<number>();
	let timer: ReturnType<typeof setTimeout> | undefined;
	async function readSearches() {
		clearTimeout(timer);
		if (!manager) return;
		const r = await api.get<{ running: SearchView[] | null; recent?: SearchView[] | null }>('/searches').catch(() => null);
		if (!r) return;
		const on = new Set((r.running ?? []).filter((x) => x.title_id && x.kind !== 'feed_check').map((x) => x.title_id!));
		for (const id of [...searching])
			if (!on.has(id)) {
				searching.delete(id);
				if (!mine.delete(id)) continue;
				const job = (r.recent ?? []).filter((x) => x.title_id === id).sort((a, b) => b.job_id - a.job_id)[0];
				const said = endedWords(job?.title_name ?? reports?.find((x) => x.title_id === id)?.title_name ?? 'it', job?.outcome);
				if (said) toasts.push(said.text, said.tone);
			}
		for (const id of on) searching.add(id);
		if (searching.size) timer = setTimeout(() => void readSearches(), 2500);
	}
	let busy = $state(0);
	async function better(r: ReportView) {
		busy = r.id;
		try {
			await api.post(`/titles/${r.title_id}/search`, searchBody(r));
			searching.add(r.title_id);
			mine.add(r.title_id);
			clearTimeout(timer);
			timer = setTimeout(() => void readSearches(), 1500);
		} catch (e) {
			toasts.push(`Could not look for a better copy of ${r.title_name}`, 'fail', { body: message(e) });
		} finally {
			busy = 0;
		}
	}

	// ---------- Fixed, with a few words ----------
	let answering = $state(0);
	let words = $state('');
	function answer(r: ReportView) {
		answering = answering === r.id ? 0 : r.id;
		words = '';
	}
	function quick(q: string) {
		words = words.includes(q) ? words.replace(q, '').replace(/\s{2,}/g, ' ').trim() : [words.trim(), q].filter(Boolean).join(' ').slice(0, 500);
	}
	async function change(r: ReportView, run: () => Promise<ReportView>, said: string) {
		busy = r.id;
		try {
			const next = await run();
			reports = (reports ?? []).map((x) => (x.id === next.id ? next : x));
			answering = 0;
			toasts.push(said, 'ok');
			void refreshInbox();
		} catch (e) {
			toasts.push(`Could not change the report about ${r.title_name}`, 'fail', { body: message(e) });
		} finally {
			busy = 0;
		}
	}

	onMount(() => {
		void load();
		void readSearches();
		const offs = [live.on('event', (x) => void (/^report_/.test((x as { Kind?: string })?.Kind ?? '') && load())), live.on('resync', () => void load())];
		return () => {
			offs.forEach((off) => off());
			clearTimeout(timer);
		};
	});
	const who = (r: ReportView) => (r.mine ? 'You' : whoName(r.made_by) || 'Someone');
	const href = (f: boolean) => to(f ? '/requests/reports?show=fixed' : '/requests/reports');
</script>

<section class="rp" data-testid="reports">
	<header class="hb-head"><h1>{reports ? reportsTitle(open.length, manager) : 'Reported problems'}</h1></header>
	<nav class="hb-tabs" aria-label="Which reports">
		<a href={href(false)} aria-current={fixed ? undefined : 'page'}>Not fixed yet{#if open.length}<em>{open.length}</em>{/if}</a>
		<a href={href(true)} aria-current={fixed ? 'page' : undefined}>Fixed</a>
	</nav>

	{#if failed && !reports}
		<div class="hb-empty"><b>Angler could not read the reports</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
	{:else if !reports}
		<p class="hb-empty">Reading the reports…</p>
	{:else}
		<div class="list">
			{#each list as r (r.id)}
				<article class="one" data-testid="report">
					<div class="top">
						<a class="c" href={to(reportHref(r))} tabindex="-1" aria-hidden="true"><HarborTide src={r.poster} name={r.title_name} square={r.title_kind === 'artist'} width={60} /></a>
						<div class="t">
							<a href={to(reportHref(r))}><b>{r.title_name}</b></a>
							<small>{factsLine(r).replaceAll(' · ', ', ')}</small>
							<p><Icon name={kindIcon(r.kind)} size={17} /><span><b>{r.kind_label}</b>{#if r.note}{': '}{r.note}{/if}</span></p>
							<small>{who(r)}, {ago(r.created_at, now)}</small>
							{#if r.state !== 'open'}<small class="ok">Fixed{r.closed_by ? ` by ${whoName(r.closed_by)}` : ''}{r.closed_at ? `, ${ago(r.closed_at, now)}` : ''}{r.reply ? `: ${r.reply}` : ''}</small>{/if}
						</div>
						{#if manager}
							<div class="hb-acts">
								{#if r.state === 'open'}
									<button type="button" class="hb-btn" disabled={busy === r.id || searching.has(r.title_id)} onclick={() => void better(r)} aria-label="Look for a better copy of {r.title_name}">{searching.has(r.title_id) ? 'Looking…' : 'Better copy'}</button>
									<button type="button" class="hb-btn y" aria-expanded={answering === r.id} onclick={() => answer(r)} aria-label="Mark {r.title_name} as fixed">Mark fixed</button>
								{:else}<button type="button" class="hb-btn" disabled={busy === r.id} onclick={() => void change(r, () => reopenReport(r.id), `${r.title_name} is open again`)}>Open again</button>{/if}
							</div>
						{/if}
					</div>
					{#if answering === r.id}
						<form onsubmit={(e) => { e.preventDefault(); void change(r, () => fixReport(r.id, words.trim()), `Marked ${r.title_name} as fixed`); }}>
							<div class="quick" role="group" aria-label="Ready words">
								{#each quickReplies(r.kind) as q (q)}<button type="button" aria-pressed={words.includes(q)} onclick={() => quick(q)}>{q}</button>{/each}
							</div>
							<div class="send">
								<!-- svelte-ignore a11y_autofocus -->
								<label class="hb-find"><input bind:value={words} autofocus maxlength="500" placeholder={r.mine ? 'A note, if you like' : `A few words for ${who(r)}, if you like`} aria-label="A few words" autocomplete="off" /></label>
								<button type="submit" class="hb-btn y" disabled={busy === r.id}>Fixed</button>
							</div>
						</form>
					{/if}
				</article>
			{:else}
				<div class="hb-empty"><b>{fixed ? 'Nothing here yet' : 'No problems reported'}</b>{fixed ? 'A report moves here once it is marked fixed.' : manager ? 'When somebody reports a bad picture, wrong sound or missing subtitles, it shows up here.' : 'Tell us about a bad picture, wrong sound or missing subtitles on the title’s own page.'}</div>
			{/each}
		</div>
	{/if}
</section>

<style>
	.rp { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); }
	.list { display: grid; gap: 12px; margin-top: 18px; }
	.one { min-width: 0; padding: 18px; border-radius: var(--r-c); background: var(--surface-1); }
	.top { display: flex; align-items: flex-start; gap: 16px; }
	.c { width: 60px; flex: none; }
	.t { flex: 1; min-width: 0; }
	.t a { color: var(--text); text-decoration: none; }
	.t a:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.t a:focus-visible { outline: none; border-radius: var(--r-s); box-shadow: var(--focus-ring); }
	b { font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	p b { font-size: inherit; }
	small { display: block; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.ok { color: var(--ok-text); }
	p { display: flex; gap: 9px; margin: 9px 0 5px; color: var(--text); font: 400 var(--fs-3)/1.45 var(--font-ui); }
	p :global(svg) { flex: none; margin-top: 3px; color: var(--text-muted); }
	p span { min-width: 0; overflow-wrap: anywhere; }
	form { display: grid; gap: 10px; margin-top: 14px; }
	.quick, .send { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; }
	.quick button { min-height: 36px; padding: 6px 13px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-2)/1.3 var(--font-ui); text-align: start; cursor: pointer; }
	.quick button:hover { background: var(--surface-3); }
	.quick button[aria-pressed='true'] { background: var(--accent-soft); }
	.quick button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.send { flex-wrap: nowrap; }
	.send .hb-find { width: min(460px, 100%); height: 40px; background: var(--surface-2); }
	@media (max-width: 767px) {
		.one { padding: 14px; }
		.top { flex-wrap: wrap; }
		.t { flex-basis: calc(100% - 76px); }
		.hb-acts { width: 100%; }
		.hb-acts .hb-btn { flex: 1; }
		.quick { justify-content: flex-start; }
		.quick button, .send .hb-find { min-height: 44px; }
	}
</style>
