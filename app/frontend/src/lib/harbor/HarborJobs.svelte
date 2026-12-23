<!-- Harbor's own jobs, a tab on the Tower page (redesign 4, batch 6; it was
     part of HarborTower.svelte): how they went in one sentence, today as a
     line from midnight to midnight, then every job with Run now. -->
<script lang="ts">
	import './harbor-tower.css';
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { api, message } from '#lib/core/api.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { ScheduleRow } from '#lib/health/index.ts';
	import HarborTitle from './HarborTitle.svelte';
	import HarborTowerDay from './HarborTowerDay.svelte';
	import { jobLines, jobsTitle } from './tower.ts';
	import { dayLine, nextUp } from './tower-bold.ts';

	const canAct = $derived(session.can('settings') && !session.kid);
	let schedules = $state<ScheduleRow[] | null>(null);
	let failed = $state('');
	let now = $state(Date.now());
	const jobs = $derived(jobLines(schedules ?? [], now));
	const next = $derived(nextUp(dayLine(schedules ?? [], now)));
	const sub = $derived(schedules ? `Angler does ${jobs.length} jobs by itself.${next ? ` Next is ${next.name} at ${next.time}.` : ''}` : '');

	async function load() {
		try {
			schedules = (await api.get<{ schedules: ScheduleRow[] }>('/schedules')).schedules ?? [];
			failed = '';
		} catch (e) {
			failed = message(e);
		}
		now = Date.now();
	}
	const running = new SvelteSet<string>();
	async function runJob(kind: string, name: string) {
		if (running.has(kind)) return;
		running.add(kind);
		try {
			const res = await api.post<{ already?: boolean }>(`/schedules/${kind}/run`);
			toasts.push(res?.already ? `${name} is already running` : `Started: ${name}`, 'ok');
			await load();
		} catch (e) {
			toasts.push(`Could not start: ${name}`, 'fail', { body: message(e) });
		} finally {
			running.delete(kind);
		}
	}

	onMount(() => {
		void load();
		let soon: ReturnType<typeof setTimeout> | undefined;
		const later = () => {
			soon ??= setTimeout(() => {
				soon = undefined;
				void load();
			}, 1200);
		};
		const off = live.on('job', later);
		const tick = setInterval(() => document.visibilityState === 'visible' && void load(), 60_000);
		return () => {
			off();
			clearInterval(tick);
			clearTimeout(soon);
		};
	});
</script>

<section class="tw" aria-label="Jobs" data-testid="harbor-jobs">
	<HarborTitle title={schedules ? jobsTitle(jobs) : 'Jobs'} {sub}>
		{#snippet actions()}{#if canAct}<a class="hb-btn" href={to('/settings/schedules')}>Change how often</a>{/if}{/snippet}
	</HarborTitle>

	{#if failed && !schedules}
		<div class="hb-empty"><b>Angler could not read its jobs</b>{failed}</div>
	{:else if !schedules}
		<p class="hb-empty" aria-busy="true">Reading the jobs…</p>
	{:else}
		<HarborTowerDay {schedules} {now} />
		<div class="hb-deck">
			{#each jobs as j (j.kind)}
				<div class="hb-row" data-testid="tower-job">
					<i class="tw-dot {j.tone}"></i>
					<div class="g"><b>{j.name}</b>{#if j.note || j.about}<small class:bad={j.tone === 'fail'}>{j.note || j.about}</small>{/if}</div>
					<div class="when"><span>{j.last === 'Not yet' ? 'Has not run yet' : `Ran ${j.last.toLowerCase()}`}</span><span class="nx">{j.next === 'Off' || j.running ? j.next : `Again ${j.next.toLowerCase()}`}</span></div>
					{#if canAct && j.canRun}<button type="button" class="hb-btn q" aria-label="Run {j.name} now" onclick={() => runJob(j.kind, j.name)} disabled={running.has(j.kind)}>{running.has(j.kind) ? 'Starting…' : 'Run now'}</button>{:else}<span class="gap"></span>{/if}
				</div>
			{:else}
				<p class="hb-empty">No jobs to show.</p>
			{/each}
		</div>
	{/if}
</section>

<style>
	.when { display: grid; grid-template-columns: 160px 130px; gap: 12px; flex: none; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.nx { color: var(--text); }
	.gap { width: 72px; flex: none; }
	@media (max-width: 860px) {
		.hb-row { flex-wrap: wrap; row-gap: 2px; }
		.hb-row .g { flex: 1 1 calc(100% - 140px); }
		.when { order: 3; display: flex; flex-wrap: wrap; flex: 1 1 100%; gap: 0 14px; padding-inline-start: 24px; }
		.gap { display: none; }
	}
</style>
