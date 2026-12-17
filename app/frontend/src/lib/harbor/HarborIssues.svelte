<!-- Harbor's Issues tab on the Tower page (Ben said yes to all 8 pieces on
     2026-12-17): everything that keeps going wrong in one list, worst first.
     The same problem is one card with how often it happened and a strip of
     the last 24 hours. Cards turn green by themselves after a quiet day
     ("Fixed in an update" when a new Harbor came in between). Copy fix list
     puts every open issue on the clipboard, ready to paste to Claude. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import HarborPageHead from './HarborPageHead.svelte';
	import HarborEmpty from './HarborEmpty.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { refreshTowerNow } from './tower-now.svelte.ts';
	import { CHIP_WORDS, bars, chipCounts, commas, copyText, fixList, issuesFor, stoppedWord, type IssueChip, type IssuesAnswer } from './issues.ts';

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

<div class="hi">
	<HarborPageHead icon="tools" title="Tower">
		{#snippet actions()}
			{#if copied}<span class="ok" role="status">{copied}</span>{/if}
			<button type="button" class="btn primary" disabled={!data || !data.open} onclick={copy}><Icon name="copy" size={16} />Copy fix list</button>
		{/snippet}
	</HarborPageHead>

	{#if manual}
		<div class="manual">
			<p>This browser would not copy by itself. Select the text below and copy it.</p>
			<textarea readonly rows="8" onfocus={(e) => e.currentTarget.select()}>{manual}</textarea>
		</div>
	{/if}

	{#if failed && !data}
		<HarborEmpty icon="alert">Harbor could not load the issues: {failed}{#snippet action()}<button type="button" class="btn" onclick={() => void load()}>Try again</button>{/snippet}</HarborEmpty>
	{:else if data}
		<div class="hp-chips" role="group" aria-label="Show">
			{#each chips as c (c.chip)}
				<button type="button" class="hp-chip" aria-pressed={chip === c.chip} onclick={() => (chip = c.chip)}>{CHIP_WORDS[c.chip]} {c.n}</button>
			{/each}
		</div>

		{#if !shown.length}
			<HarborEmpty icon="check">{chip === 'open' ? 'Nothing keeps going wrong. Harbor checks its log, every outside site and every page all the time.' : 'Nothing here.'}</HarborEmpty>
		{:else}
			<ul class="list">
				{#each shown as i (i.key)}
					<li class="card" class:quiet={i.state !== 'open'}>
						<i class="dot {i.level}" aria-hidden="true"></i>
						<div class="body">
							<h2>{i.title}</h2>
							<p class="text">{i.text}</p>
							<div class="tags">
								{#each i.tags as t (t)}<span>{t}</span>{/each}
								{#if stoppedWord(i)}<span class="green">{stoppedWord(i)}</span>{/if}
							</div>
							<p class="did">What Harbor did: {i.did}</p>
							<div class="acts">
								{#if i.href && i.button}<a class="btn sm" href={to(i.href)}>{i.button}</a>{/if}
								{#if canAct && i.state === 'open'}<button type="button" class="btn sm" disabled={busy === i.key} onclick={() => void hide(i.key, 7)}>Hide for a week</button>{/if}
								{#if canAct && i.state === 'hidden'}<button type="button" class="btn sm" disabled={busy === i.key} onclick={() => void hide(i.key, 0)}>Show again</button>{/if}
							</div>
						</div>
						<div class="side">
							<div class="cnt"><b>{commas(i.count)}</b> {i.count_word}</div>
							<div class="strip {i.level}" aria-label="The last 24 hours">
								{#each bars(i.hours) as h, n (n)}<i style:height="{h}%"></i>{/each}
							</div>
							<div class="sl"><span>24 h ago</span><span>now</span></div>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>

<style>
	.hi { display: grid; gap: 16px; min-width: 0; padding: 0 0 64px; font: 400 var(--fs-2)/1.45 var(--font-ui); color: var(--text); }
	.ok { color: var(--accent-text); font-size: var(--fs-2); }
	.manual { display: grid; gap: 8px; padding: 14px 16px; border-radius: var(--r-c); background: var(--surface-1); border: 1px solid var(--line); }
	.manual p { margin: 0; color: var(--text-muted); }
	.manual textarea { width: 100%; font: 400 var(--fs-2)/1.4 var(--font-ui); color: var(--text); background: var(--surface-2); border: 1px solid var(--line); border-radius: var(--r-b); padding: 10px; }
	.list { list-style: none; margin: 0; padding: 0; display: grid; gap: 12px; }
	.card { display: grid; grid-template-columns: 12px minmax(0, 1fr) 240px; gap: 6px 16px; padding: 16px 18px; border-radius: var(--r-c); background: var(--surface-1); border: 1px solid var(--line); }
	.card.quiet { background: transparent; border-style: dashed; }
	.dot { width: 10px; height: 10px; border-radius: var(--r-pill); margin-top: 7px; }
	.red { --c: var(--harbor-red); }
	.amber { --c: var(--harbor-amber); }
	.green { --c: var(--harbor-mint); }
	.dot { background: var(--c); }
	.body { min-width: 0; }
	h2 { margin: 0; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	.text { margin: 2px 0 0; color: var(--text-muted); overflow-wrap: anywhere; }
	.tags { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 8px; }
	.tags span { font-size: var(--fs-1); color: var(--text-muted); background: var(--surface-2); border-radius: var(--r-s); padding: 2px 8px; }
	.tags span.green { color: var(--harbor-mint); }
	.did { margin: 8px 0 0; color: var(--accent-text); }
	.acts { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 10px; }
	.cnt { color: var(--text-muted); }
	.cnt b { font: 600 var(--fs-5)/1.1 var(--font-ui); color: var(--text); }
	.strip { display: flex; align-items: flex-end; gap: 2px; height: 34px; margin-top: 6px; }
	.strip i { flex: 1; min-width: 0; background: var(--c); border-radius: var(--r-s) var(--r-s) 0 0; opacity: 0.9; }
	.card.quiet .strip i { opacity: 0.5; }
	.sl { display: flex; justify-content: space-between; font-size: var(--fs-1); color: var(--text-faint); margin-top: 3px; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { height: 36px; padding: 0 14px; background: transparent; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 760px) {
		.card { grid-template-columns: 12px minmax(0, 1fr); padding: 12px 14px; }
		.side { grid-column: 2; }
		.btn.sm { min-height: 44px; }
	}
</style>
