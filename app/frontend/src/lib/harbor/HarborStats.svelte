<!-- Harbor's Stats tab on the Tower page (Ben said yes 2026-12-17, piece I6;
     redrawn in redesign 4, batch 6): numbers that show a problem before it
     becomes one. Does each outside site work, do the background jobs and
     schedule checks finish in time, are the pages quick, and does what Harbor
     sends to download actually arrive. -->
<script lang="ts">
	import './harbor-tower.css';
	import HarborTitle from './HarborTitle.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { commas, secs, shareTone, statsTitle, type StatsAnswer } from './issues.ts';

	type Range = '24h' | '7d' | '30d';
	const RANGES: { id: Range; label: string }[] = [
		{ id: '24h', label: 'A day' },
		{ id: '7d', label: 'A week' },
		{ id: '30d', label: 'A month' }
	];
	let range = $state<Range>('24h');
	let data = $state<StatsAnswer | null>(null);
	let failed = $state('');
	let asked = 0;

	async function load(r: Range) {
		const n = ++asked;
		try {
			const d = await api.alone<StatsAnswer>(`/harbor/stats?range=${r}`, new AbortController().signal);
			if (n === asked) (data = d), (failed = '');
		} catch (e) {
			if (n === asked) failed = message(e);
		}
	}
	$effect(() => {
		void load(range);
	});

	const path = $derived(
		data
			? [
					{ label: 'Sent to download', n: data.downloads.sent, tone: '' },
					{ label: 'Downloaded', n: data.downloads.finished, tone: '' },
					{ label: 'On your shelves', n: data.downloads.imported, tone: '' },
					{ label: 'Failed', n: data.downloads.failed, tone: 'warn' },
					{ label: 'Turned down', n: data.downloads.refused, tone: 'warn' }
				]
			: []
	);
	const most = $derived(Math.max(1, ...path.map((f) => f.n)));
	const slowestPage = $derived(Math.max(1, ...(data?.pages ?? []).map((p) => p.load_s)));
	const slowestJob = $derived(Math.max(1, ...(data?.jobs ?? []).map((j) => j.max_s)));
	const pct = (n: number, of: number) => `${Math.min(100, Math.max(2, (n / of) * 100))}%`;
	/** Long lists show their first few until you ask for the rest. */
	const FEW = 6;
	let all = $state<Record<string, boolean>>({});
	const few = <T,>(k: string, xs: T[]) => (all[k] ? xs : xs.slice(0, FEW));
</script>

{#snippet rest(k: string, n: number)}
	{#if n > FEW}<button type="button" class="hb-btn q rest" onclick={() => (all[k] = !all[k])}>{all[k] ? 'Show fewer' : `Show all ${n}`}</button>{/if}
{/snippet}
{#snippet line(name: string, note: string, bad: string, width: string, tone: string, value: string, title: string)}
	<div class="ln" {title}>
		<span class="nm">{name}{#if note}<small class={bad}>{note}</small>{/if}</span>
		<span class="tw-bar"><i class={tone} style:width={width}></i></span>
		<b>{value}</b>
	</div>
{/snippet}

<section class="tw" aria-label="Stats">
	<HarborTitle title={data ? statsTitle(data) : 'Stats'} sub="The numbers that show trouble before you notice it.">
		{#snippet actions()}
			<div class="hb-seg" role="group" aria-label="How far back">
				{#each RANGES as r (r.id)}<button type="button" aria-pressed={range === r.id} onclick={() => (range = r.id)}>{r.label}</button>{/each}
			</div>
		{/snippet}
	</HarborTitle>

	{#if failed && !data}
		<div class="hb-empty"><b>Harbor could not load the numbers</b>{failed}</div>
		<button type="button" class="hb-btn again" onclick={() => void load(range)}>Try again</button>
	{:else if data}
		<div class="hb-deck tw-read" style:--n="4">
			<div class="r {data.open ? 'wait' : ''}"><span>Keeps going wrong</span><b>{data.open}</b><small>{data.new_today ? `${data.new_today} new today` : 'Nothing new today'}</small></div>
			<div class="r"><span>Warnings in Harbor's log</span><b>{commas(data.log_errors)}</b><small>{data.log_top ? `${commas(data.log_top)} are the same one` : 'None repeating'}</small></div>
			<div class="r {data.sites_all - data.sites_ok ? 'wait' : ''}"><span>Outside sites working</span><b>{data.sites_ok} of {data.sites_all}</b><small>{data.sites_all - data.sites_ok ? `${data.sites_all - data.sites_ok} not answering` : 'All of them'}</small></div>
			<div class="r {data.freezes ? 'wait' : ''}"><span>Page freezes</span><b>{commas(data.freezes)}</b><small>{data.freezes ? `Most on ${data.freeze_page}` : 'None'}</small></div>
		</div>

		<div class="tw-two even">
			<div class="tw-col">
				<section class="hb-deck">
					<div class="hb-dh"><h2>Outside sites</h2><p>how often they answered</p></div>
					{#each few('sites', data.sites) as s (s.kind + s.name)}
						{@render line(s.name, s.label, '', `${Math.max(2, s.share)}%`, s.share < 0 ? 'bad' : shareTone(s.share), s.share < 0 ? 'Resting' : `${s.share}%`, `${commas(s.tries)} tries, ${commas(s.worked)} worked, ${commas(s.refused)} refused, ${commas(s.no_answer)} no answer${s.rested ? `, ${commas(s.rested)} skipped while resting` : ''}`)}
					{:else}
						<p class="hb-empty">No outside site was asked in this time.</p>
					{/each}
					{@render rest('sites', data.sites.length)}
				</section>

				<section class="hb-deck">
					<div class="hb-dh"><h2>Downloads</h2><p>from sent to on your shelves</p></div>
					{#each path as f (f.label)}
						{@render line(f.label, '', '', f.n ? pct(f.n, most) : '0%', f.tone, commas(f.n), '')}
					{/each}
					<p class="note">"Turned down" means the file came in but Harbor was not sure enough to file it, so it looks for another.</p>
				</section>
			</div>

			<div class="tw-col">
				<section class="hb-deck">
					<div class="hb-dh"><h2>Pages</h2><p>seconds until they show</p></div>
					{#each few('pages', data.pages) as p (p.path)}
						{@render line(p.name, p.loops ? 'Asks in a loop' : p.freezes ? `${p.freezes} ${p.freezes === 1 ? 'freeze' : 'freezes'}` : `asks Tower for ${commas(Math.round(p.asks_per_open))} things`, p.loops || p.freezes ? 'bad' : '', pct(p.load_s, slowestPage), p.loops || p.freezes ? 'bad' : p.load_s > 3 ? 'warn' : '', secs(p.load_s), `${commas(p.opens)} visits, ${commas(p.asks)} asks`)}
					{:else}
						<p class="hb-empty">No page reported in this time. Pages report once a minute while they are open.</p>
					{/each}
					{@render rest('pages', data.pages.length)}
				</section>

				<section class="hb-deck">
					<div class="hb-dh"><h2>Background jobs</h2><p>the slowest run of each</p></div>
					{#each few('jobs', data.jobs) as j (j.kind)}
						{@render line(j.name, j.failed ? `${commas(j.failed)} failed` : '', 'warn', pct(j.max_s, slowestJob), j.failed ? 'warn' : '', secs(j.max_s), `${commas(j.runs)} runs, about ${secs(j.avg_s)} each`)}
					{:else}
						<p class="hb-empty">No job ran in this time.</p>
					{/each}
					{@render rest('jobs', data.jobs.length)}
				</section>

				{#if data.checks.length}
					<section class="hb-deck">
						<div class="hb-dh"><h2>Schedule checks</h2><p>against their time limit</p></div>
						{#each few('checks', data.checks) as c (c.kind)}
							{@const max = c.limit_s || 20}
							{@render line(c.name, c.over ? `ran out of time ${commas(c.over)} ${c.over === 1 ? 'time' : 'times'}` : '', 'bad', pct(c.max_s, max), c.max_s >= max ? 'bad' : c.max_s >= max / 2 ? 'warn' : '', `${secs(c.max_s)} of ${secs(max)}`, `${commas(c.runs)} checks`)}
						{/each}
						{@render rest('checks', data.checks.length)}
					</section>
				{/if}
			</div>
		</div>
	{/if}
</section>

<style>
	.again { align-self: flex-start; }
	.even { grid-template-columns: repeat(2, minmax(0, 1fr)); }
	.ln { display: grid; grid-template-columns: minmax(0, 170px) minmax(0, 1fr) minmax(52px, auto); align-items: center; gap: 14px; min-height: 44px; padding: 6px 0; font: 400 var(--fs-2)/1.35 var(--font-ui); }
	.nm { min-width: 0; color: var(--text); overflow-wrap: anywhere; }
	.nm small { display: block; color: var(--text-muted); font: 400 var(--fs-1)/1.35 var(--font-ui); }
	.nm small.warn { color: var(--wait-text); }
	.nm small.bad { color: var(--fail-text); }
	.ln b { font-weight: 500; text-align: end; white-space: nowrap; font-variant-numeric: tabular-nums; }
	.rest { margin: 4px 0 0 -15px; }
	.note { margin: 10px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	@media (max-width: 1100px) { .even { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 560px) {
		.ln { grid-template-columns: minmax(0, 1fr) auto; row-gap: 5px; }
		.ln .tw-bar { grid-column: 1 / -1; grid-row: 2; }
	}
</style>
