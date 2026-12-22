<!-- Harbor: the switch-over check (Ben 2026-11-30, redrawn in redesign 4,
     batch 7). One row per kind says which app does it today, and every night Harbor makes a pretend ask for
     each kind on its own sites. An old app is turned off only after its row
     has had seven good nights. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { nightDots, type SwitchView } from './media.ts';
	import HarborTitle from './HarborTitle.svelte';
	import HarborPractice from './HarborPractice.svelte';
	import HarborSwitchApps from './HarborSwitchApps.svelte';
	import './harbor-tower.css';

	let view = $state<SwitchView | null>(null);
	let failed = $state('');
	let busy = $state(false);

	async function load() {
		failed = '';
		try {
			view = await api.get<SwitchView>('/harbor/switchover');
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	async function run() {
		busy = true;
		try {
			const r = await api.post<{ words: string }>('/harbor/switchover/run', {});
			toasts.push(r.words, 'ok');
			setTimeout(() => void load(), 90_000);
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = false;
		}
	}
	const cards = $derived(view?.cards ?? []);
	const ready = $derived(cards.filter((c) => c.ready).length);
	const title = $derived(!view ? 'Switch-over' : ready === cards.length ? 'Harbor can take over every kind' : ready ? `Harbor can take over ${ready} of ${cards.length} kinds` : 'Harbor is still being tested');
	const ran = $derived(view?.ran ? ` Last test ${new Date(view.ran).toLocaleString('en-US', { weekday: 'short', hour: 'numeric', minute: '2-digit' })}.` : '');
</script>

<section class="tw" data-testid="harbor-switchover">
	<HarborTitle {title} sub={view ? `${view.note}${ran}` : 'Which app does each kind today, and whether Harbor could take it over.'}>
		{#snippet actions()}<button type="button" class="hb-btn" disabled={busy} onclick={() => void run()}><Icon name="refresh" size={17} />Test every kind now</button>{/snippet}
	</HarborTitle>
	{#if view?.watch_only}<p class="hb-note"><Icon name="eye" size={18} /><span>Harbor is only watching for now, so the old apps keep doing the work. Nothing is turned off until you press Move to Harbor.</span></p>{/if}

	<HarborSwitchApps />

	<section class="hb-deck" aria-labelledby="kinds-h">
		<div class="hb-dh"><h2 id="kinds-h">Seven good nights in a row</h2></div>
		<p class="lead">Every night around 3:30 AM Harbor pretends to ask for one of each kind on its own sites. A kind is ready after seven good nights in a row.</p>
		{#if failed}
			<p class="hb-empty">{failed}</p>
		{:else if !view}
			<p class="hb-empty">Loading…</p>
		{:else}
			{#each cards as c (c.kind)}
				<div class="hb-row kind" data-testid="switch-{c.kind}">
					<span class="tw-dot {c.state}"></span>
					<div class="g"><b>{c.name} <span>{c.by} today</span></b><small class:bad={c.state === 'red'}>{c.line}</small></div>
					<div class="nights">
						{#if c.nights?.length}<span class="dots" title="The last nights, oldest first" aria-hidden="true">{#each nightDots(c.nights) as d, i (i)}<i class:bad={d === 'bad'}></i>{/each}</span>{/if}
						<small class:ready={c.ready}>{c.ready ? 'Ready' : `${Math.min(c.green, 7)} of 7 nights`}</small>
					</div>
				</div>
			{/each}
		{/if}
	</section>

	<HarborPractice />
</section>

<style>
	.lead { max-width: 76ch; margin: 0 0 8px; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	.nights { flex: none; display: flex; align-items: center; gap: 16px; }
	.dots { display: flex; gap: 5px; }
	.dots i { width: 9px; height: 9px; border-radius: var(--r-pill); background: var(--accent); }
	.dots i.bad { background: var(--fail); }
	.nights small { width: 92px; margin: 0; text-align: end; }
	.nights .ready { color: var(--accent-text); }
	@media (max-width: 767px) {
		.kind { flex-wrap: wrap; }
		.nights { width: 100%; justify-content: space-between; padding-inline-start: 24px; }
	}
</style>
