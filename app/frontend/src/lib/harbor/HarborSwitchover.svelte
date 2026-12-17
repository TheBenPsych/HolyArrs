<!-- Harbor: the switch-over check (Ben 2026-11-30). One card per kind says
     which app does it today, and every night Harbor makes a pretend ask for
     each kind on its own sites. An old app is turned off only after its card
     has been green for a week. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { nightDots, type SwitchView } from './media.ts';
	import HarborPractice from './HarborPractice.svelte';
	import HarborSwitchApps from './HarborSwitchApps.svelte';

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
	const ready = $derived((view?.cards ?? []).filter((c) => c.ready).length);
</script>

<section class="hm-page" data-testid="harbor-switchover">
	<nav><a class="hm-link hm-small" href={to('/tower')}><Icon name="chevronLeft" size={14} /> Tower</a></nav>
	<header class="hm-top">
		<span class="hm-ico" aria-hidden="true"><Icon name="gauge" size={22} /></span>
		<div class="hm-grow">
			<h1>Switch-over check</h1>
			<span class="hm-sub">Which app does each kind today, and whether Harbor could take it over. A pretend ask runs every night around 3:30 AM.</span>
		</div>
		<button type="button" class="hm-btn" disabled={busy} onclick={() => void run()}><Icon name="refresh" size={16} />Test every kind now</button>
	</header>

	{#if failed}
		<div class="hm-card"><p class="hm-empty">{failed}</p></div>
	{:else if !view}
		<p class="hm-note">Loading…</p>
	{:else}
		<p class="hm-al" class:ok={ready === view.cards.length}>
			<span class="hm-ai"><Icon name={ready === view.cards.length ? 'check' : 'alert'} size={18} /></span>
			<span>{view.note}{view.ran ? ` Last test: ${new Date(view.ran).toLocaleString('en-US', { weekday: 'short', hour: 'numeric', minute: '2-digit' })}.` : ''}</span>
		</p>
		<div class="hm-kc">
			{#each view.cards as c (c.kind)}
				<div class="hm-k" data-testid="switch-{c.kind}">
					<div class="hm-kh"><b>{c.name}</b><span class="hm-dot" class:amber={c.state === 'amber'} class:red={c.state === 'red'}></span></div>
					<span class="hm-ln">Today: <b>{c.by}</b></span>
					<span class="hm-ln">{c.line}</span>
					{#if c.nights?.length}
						<span class="hm-nights" title="The last nights, oldest first">{#each nightDots(c.nights) as d, i (i)}<i class:bad={d === 'bad'}></i>{/each}</span>
					{/if}
					<span class="hm-ln">{c.ready ? 'Ready: the old app can be turned off.' : `${Math.min(c.green, 7)} of 7 green nights`}</span>
				</div>
			{/each}
		</div>
		{#if view.watch_only}<p class="hm-note">Harbor is only watching for now, so the old apps keep doing the work. Nothing is turned off until you press Move to Harbor below.</p>{/if}
	{/if}
	<HarborSwitchApps />
	<HarborPractice />
</section>
