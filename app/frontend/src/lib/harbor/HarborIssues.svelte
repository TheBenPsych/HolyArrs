<!-- Harbor's Issues tab on the Tower page (Ben said yes to all 8 pieces on
     2026-12-17; redrawn in redesign 4, batch 6): everything that keeps going
     wrong in one list, worst first. The same problem is one row with how
     often it happened and a strip of the last 24 hours. Rows go quiet by
     themselves after a calm day ("Fixed in an update" when a new Harbor came
     in between). Copy fix list puts every open issue on the clipboard, ready
     to paste to Claude. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import './harbor-tower.css';
	import HarborTitle from './HarborTitle.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { refreshTowerNow } from './tower-now.svelte.ts';
	import { CHIP_WORDS, bars, chipCounts, commas, copyText, fixList, issuesFor, issuesTitle, stoppedWord, tagLine, type IssueChip, type IssuesAnswer } from './issues.ts';

	const canAct = $derived(session.can('settings') && !session.kid);
	let data = $state<IssuesAnswer | null>(null);
	let failed = $state('');
	let chip = $state<IssueChip>('open');
	let busy = $state('');
	let copied = $state('');
	let manual = $state('');

	const chips = $derived(data ? chipCounts(data.issues) : []);
	const shown = $derived(data ? issuesFor(data.issues, chip) : []);

	async function load() {
		try {
			data = await api.alone<IssuesAnswer>('/harbor/issues', new AbortController().signal);
			failed = '';
		} catch (e) {
			failed = message(e);
		}
	}

	async function hide(key: string, days: number) {
		busy = key;
		try {
			data = await api.post<IssuesAnswer>('/harbor/issues/hide', { key, days });
			void refreshTowerNow();
		} catch (e) {
			toasts.push('Harbor did not take that', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}

	async function copy() {
		if (!data) return;
		const text = fixList(data);
		manual = '';
		if (await copyText(text)) {
			copied = 'Copied. Paste it to Claude.';
			setTimeout(() => (copied = ''), 4000);
		} else manual = text;
	}

	onMount(() => {
		void load();
		const t = setInterval(() => document.visibilityState === 'visible' && void load(), 60_000);
		return () => clearInterval(t);
	});
</script>

<section class="tw" aria-label="Issues">
	<HarborTitle title={data ? issuesTitle(data) : 'Issues'} sub="Harbor watches its log, every outside site and every page, and writes down what keeps happening.">
		{#snippet actions()}
			{#if copied}<span class="copied" role="status">{copied}</span>{/if}
			<button type="button" class="hb-btn y" disabled={!data || !data.open} onclick={copy}><Icon name="copy" size={17} />Copy fix list</button>
		{/snippet}
	</HarborTitle>

	{#if manual}
		<div class="hb-deck manual">
			<p>This browser would not copy by itself. Select the text below and copy it.</p>
			<textarea readonly rows="8" onfocus={(e) => e.currentTarget.select()}>{manual}</textarea>
		</div>
	{/if}

	{#if failed && !data}
		<div class="hb-empty"><b>Harbor could not load the issues</b>{failed}</div>
		<button type="button" class="hb-btn again" onclick={() => void load()}>Try again</button>
	{:else if data}
		{#if chips.length > 1}
			<div class="hb-seg pick" role="group" aria-label="Show">
				{#each chips as c (c.chip)}
					<button type="button" aria-pressed={chip === c.chip} onclick={() => (chip = c.chip)}>{CHIP_WORDS[c.chip]} {c.n}</button>
				{/each}
			</div>
		{/if}

		{#if !shown.length}
			<div class="hb-empty"><b>{chip === 'open' ? 'Nothing keeps going wrong' : 'Nothing here'}</b>{chip === 'open' ? 'Harbor keeps looking all the time. Anything that repeats shows up here by itself.' : ''}</div>
		{:else}
			<ul class="hb-deck list">
				{#each shown as i (i.key)}
					<li class:quiet={i.state !== 'open'}>
						<i class="tw-dot {i.state === 'open' ? i.level : ''}"></i>
						<div class="words">
							<h2>{i.title}</h2>
							<p>{i.text}</p>
							<p class="did">{stoppedWord(i) ? `${stoppedWord(i)}. ` : ''}{i.did}</p>
							{#if i.tags.length}<small>{tagLine(i.tags)}</small>{/if}
							<div class="acts">
								{#if i.href && i.button}<a class="hb-btn" href={to(i.href)}>{i.button}</a>{/if}
								{#if canAct && i.state === 'open'}<button type="button" class="hb-btn q" disabled={busy === i.key} onclick={() => void hide(i.key, 7)}>Hide for a week</button>{/if}
								{#if canAct && i.state === 'hidden'}<button type="button" class="hb-btn" disabled={busy === i.key} onclick={() => void hide(i.key, 0)}>Show again</button>{/if}
							</div>
						</div>
						<div class="side">
							<p><b>{commas(i.count)}</b> {i.count_word}</p>
							<div class="strip {i.level}" role="img" aria-label="The last 24 hours">
								{#each bars(i.hours) as h, n (n)}<i style:height="{h}%"></i>{/each}
							</div>
							<div class="ends"><span>A day ago</span><span>Now</span></div>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>

<style>
	.copied { color: var(--accent-text); font-size: var(--fs-2); }
	.pick { justify-self: start; align-self: flex-start; max-width: 100%; overflow-x: auto; scrollbar-width: none; }
	.again { align-self: flex-start; }
	.manual p { margin: 0 0 10px; color: var(--text-muted); font-size: var(--fs-2); }
	.manual textarea { width: 100%; padding: 12px 14px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.list { margin: 0; padding-block: 0; list-style: none; }
	li { display: grid; grid-template-columns: 9px minmax(0, 1fr) 220px; gap: 6px 16px; padding: 20px 0; }
	li + li { border-top: 1px solid var(--line); }
	li > .tw-dot { margin-top: 7px; }
	li.quiet .strip { opacity: 0.5; }
	h2 { margin: 0; font: 500 var(--fs-3)/1.4 var(--font-ui); }
	.words p { max-width: 76ch; margin: 3px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); overflow-wrap: anywhere; }
	.words .did { color: var(--text); }
	small { display: block; margin-top: 4px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.acts { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 12px; }
	.acts > .q:first-child { margin-inline-start: -15px; }
	.side p { margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.side b { color: var(--text); font: 500 var(--fs-4)/1.2 var(--font-ui); }
	.strip { display: flex; align-items: flex-end; gap: 2px; height: 36px; margin-top: 8px; }
	.strip i { flex: 1; min-width: 0; border-radius: var(--r-s) var(--r-s) 0 0; background: var(--wait); }
	.strip.red i { background: var(--fail); }
	.strip.green i { background: var(--accent); }
	.ends { display: flex; justify-content: space-between; margin-top: 5px; color: var(--text-muted); font: 400 var(--fs-1)/1.3 var(--font-ui); }
	@media (max-width: 860px) {
		li { grid-template-columns: 9px minmax(0, 1fr); padding: 16px 0; }
		.side { grid-column: 2; margin-top: 8px; }
	}
</style>
