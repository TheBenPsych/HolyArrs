<!-- Leaving soon: what the clean-up rules picked, soonest first. Nothing here
     removes anything: a title goes on its own day, and Keep takes it off the
     list for good. People who may not change it see what to watch first. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { daysUntil, titleArt, whyWords, type LeavingTitle } from '#lib/mediafiles/index.ts';
	import HarborTide from './HarborTide.svelte';
	import HarborTitle from './HarborTitle.svelte';
	import { leavingTitle } from './library.ts';
	import { gb } from './shelves.ts';

	let titles = $state<LeavingTitle[]>([]);
	let art = $state<Map<number, string>>(new Map());
	let loaded = $state(false);
	let failed = $state('');
	let busy = $state(0);
	const mayKeep = $derived(session.can('users'));
	const bytes = $derived(titles.reduce((n, t) => n + t.bytes, 0));

	async function load() {
		try {
			titles = (await api.get<{ titles: LeavingTitle[] }>('/library/leaving-soon')).titles ?? [];
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			loaded = true;
		}
	}
	onMount(() => {
		void load();
		void titleArt().then((m) => (art = m));
	});

	async function keep(x: LeavingTitle) {
		busy = x.id;
		try {
			await api.put(`/titles/${x.id}/keep`, { keep: true });
			titles = titles.filter((y) => y.id !== x.id);
			toasts.push(`${x.name} stays. No clean-up rule picks it again.`, 'ok');
		} catch (e) {
			toasts.push(`Angler could not keep ${x.name}.`, 'fail', { body: message(e) });
		} finally {
			busy = 0;
		}
	}

	const day = (iso: string) => new Date(iso).toLocaleDateString('en-US', { weekday: 'long', month: 'short', day: 'numeric' });
	const left = (n: number) => (n === 0 ? 'Today' : n === 1 ? 'Tomorrow' : `${n} days left`);
	const facts = (x: LeavingTitle) => [x.year ? String(x.year) : '', gb(x.bytes), mayKeep ? whyWords(x.why).split(' · ').join(', ').toLowerCase() : ''].filter(Boolean).join(', ');
</script>

<section class="lv" data-testid="harbor-leaving">
	<HarborTitle title={loaded && !failed ? leavingTitle(titles.map((t) => daysUntil(t.leaves_at))) : 'Leaving soon'} sub={titles.length ? (mayKeep ? `${gb(bytes)} in all. Keep one to take it off this list for good` : 'Watch these first') : ''}>
		{#snippet actions()}{#if session.can('settings')}<a class="hb-btn" href={to('/settings/cleanup')}><Icon name="settings" size={16} />Change the rules</a>{/if}{/snippet}
	</HarborTitle>

	{#if failed}
		<div class="hb-empty"><b>Angler could not load this list</b>{failed} <button type="button" class="hb-btn" onclick={() => ((loaded = false), void load())}>Try again</button></div>
	{:else if !loaded}
		<p class="hb-empty" aria-busy="true">Reading the clean-up rules…</p>
	{:else if !titles.length}
		<div class="hb-empty"><b>Everything stays</b>When a clean-up rule picks something, it shows here some days before it goes.</div>
	{:else}
		<div class="hb-deck" role="list" aria-label="Leaving soon">
			{#each titles as x (x.id)}
				{@const n = daysUntil(x.leaves_at)}
				<div class="hb-row" role="listitem" data-testid="leaving-title">
					<a class="c" href={to(`/library/${x.id}`)} tabindex="-1" aria-hidden="true"><HarborTide src={art.get(x.id)} name={x.name} width={44} /></a>
					<div class="g"><a href={to(`/library/${x.id}`)}><b>{x.name}</b></a><small>{facts(x)}</small></div>
					<span class="day" class:soon={n <= 1}>{left(n)}<small>{day(x.leaves_at)}</small></span>
					{#if mayKeep}<button type="button" class="hb-btn y" disabled={busy === x.id} onclick={() => void keep(x)} data-testid="leaving-keep">Keep</button>{/if}
				</div>
			{/each}
		</div>
	{/if}
</section>

<style>
	.lv { min-width: 0; padding-bottom: 64px; font-family: var(--font-ui); color: var(--text); }
	.hb-row .c { width: 44px; }
	.day { flex: none; color: var(--text); font: 500 var(--fs-2)/1.3 var(--font-ui); text-align: end; }
	.day.soon { color: var(--fail-text); }
	.hb-row .hb-btn { margin-inline-start: 10px; }
	@media (max-width: 767px) {
		.hb-row .hb-btn { margin-inline-start: 0; }
		.day small { display: none; }
	}
</style>
