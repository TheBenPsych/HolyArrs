<!-- Harbor's Stats tab on the Tower page (Ben said yes 2026-12-17, piece I6):
     numbers that show a problem before it becomes one. Does each outside site
     work, do the background jobs and schedule checks finish in time, are
     the pages quick, and does what Harbor grabs actually arrive. -->
<script lang="ts">
	import HarborPageHead from './HarborPageHead.svelte';
	import HarborEmpty from './HarborEmpty.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { commas, secs, shareTone, type StatsAnswer } from './issues.ts';

	type Range = '24h' | '7d' | '30d';
	const RANGES: { id: Range; label: string }[] = [
		{ id: '24h', label: 'Last 24 hours' },
		{ id: '7d', label: '7 days' },
		{ id: '30d', label: '30 days' }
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

	const funnel = $derived(
		data
			? [
					{ label: 'Sent to download', n: data.downloads.sent, tone: '' },
					{ label: 'Downloaded', n: data.downloads.finished, tone: '' },
					{ label: 'Filed', n: data.downloads.imported, tone: '' },
					{ label: 'Failed', n: data.downloads.failed, tone: 'warn' },
					{ label: 'Turned down', n: data.downloads.refused, tone: 'warn' }
				]
			: []
	);
	const funnelTop = $derived(Math.max(1, ...funnel.map((f) => f.n)));
	const slowestPage = $derived(Math.max(1, ...(data?.pages ?? []).map((p) => p.load_s)));
	const slowestJob = $derived(Math.max(1, ...(data?.jobs ?? []).map((j) => j.max_s)));
</script>

<div class="hs">
	<HarborPageHead icon="tools" title="Tower" />
	<div class="hp-chips" role="group" aria-label="Time range">
		{#each RANGES as r (r.id)}
			<button type="button" class="hp-chip" aria-pressed={range === r.id} onclick={() => (range = r.id)}>{r.label}</button>
		{/each}
	</div>

	{#if failed && !data}
		<HarborEmpty icon="alert">Harbor could not load the numbers: {failed}{#snippet action()}<button type="button" class="btn" onclick={() => void load(range)}>Try again</button>{/snippet}</HarborEmpty>
	{:else if data}
		<div class="tiles">
			<div class="tile"><span>Open issues</span><b>{data.open}</b><small>{data.new_today} new today</small></div>
			<div class="tile"><span>Warnings and errors in Harbor's log</span><b>{commas(data.log_errors)}</b><small>{data.log_top ? `${commas(data.log_top)} are one message` : 'None repeating'}</small></div>
			<div class="tile"><span>Outside sites working</span><b>{data.sites_ok} of {data.sites_all}</b><small>{data.sites_all - data.sites_ok ? `${data.sites_all - data.sites_ok} refusing or not answering` : 'All of them'}</small></div>
			<div class="tile"><span>Page freezes</span><b>{commas(data.freezes)}</b><small>{data.freezes ? `Most on ${data.freeze_page}` : 'None'}</small></div>
		</div>

		<div class="two">
			<section class="pan">
				<h2>Outside sites: share of tries that worked</h2>
				{#if data.sites.length}
					{#each data.sites as s (s.kind + s.name)}
						<div class="row" title="{commas(s.tries)} tries, {commas(s.worked)} worked, {commas(s.refused)} refused, {commas(s.no_answer)} no answer{s.rested ? `, ${commas(s.rested)} skipped while resting` : ''}">
							<span class="nm">{s.name}<small>{s.label}</small></span>
							<span class="track"><i class={s.share < 0 ? 'bad' : shareTone(s.share)} style:width="{Math.max(2, s.share)}%"></i></span>
							<b>{s.share < 0 ? 'Resting' : `${s.share}%`}</b>
						</div>
					{/each}
				{:else}
					<p class="none">No outside site was asked in this time.</p>
				{/if}
				<p class="note">Search sites, subtitle sites and info sources. Point at a row for its numbers.</p>
			</section>

			<section class="pan">
				<h2>Background jobs: slowest run</h2>
				{#if data.jobs.length}
					{#each data.jobs.slice(0, 12) as j (j.kind)}
						<div class="row" title="{commas(j.runs)} runs, {commas(j.failed)} failed, about {secs(j.avg_s)} each">
							<span class="nm">{j.name}{#if j.failed}<small class="warn">{commas(j.failed)} failed</small>{/if}</span>
							<span class="track"><i class={j.failed ? 'warn' : 'good'} style:width="{Math.max(2, (j.max_s / slowestJob) * 100)}%"></i></span>
							<b>{secs(j.max_s)}</b>
						</div>
					{/each}
				{:else}
					<p class="none">No job ran in this time.</p>
				{/if}
				{#if data.checks.length}
					<h3>Schedule checks against their time limit</h3>
					{#each data.checks.slice(0, 8) as c (c.kind)}
						<div class="row" title="{commas(c.runs)} checks, {commas(c.over ?? 0)} ran out of time">
							<span class="nm">{c.name}</span>
							<span class="track"><i class={c.max_s >= (c.limit_s ?? 20) ? 'bad' : c.max_s >= (c.limit_s ?? 20) / 2 ? 'warn' : 'good'} style:width="{Math.min(100, Math.max(2, (c.max_s / (c.limit_s || 20)) * 100))}%"></i></span>
							<b>{secs(c.max_s)} / {secs(c.limit_s ?? 20)}</b>
						</div>
					{/each}
				{/if}
			</section>

			<section class="pan">
				<h2>Pages: time to show and asks to Tower</h2>
				{#if data.pages.length}
					{#each data.pages.slice(0, 14) as p (p.path)}
						<div class="row" title="{commas(p.opens)} visits, {commas(p.asks)} asks{p.freezes ? `, froze ${p.freezes} times` : ''}{p.loops ? ', asked in a loop' : ''}">
							<span class="nm">{p.name}{#if p.freezes || p.loops}<small class="bad">{p.loops ? 'Loop' : `${p.freezes} ${p.freezes === 1 ? 'freeze' : 'freezes'}`}</small>{/if}</span>
							<span class="track"><i class={p.loops || p.freezes ? 'bad' : p.load_s > 3 ? 'warn' : 'good'} style:width="{Math.max(2, (p.load_s / slowestPage) * 100)}%"></i></span>
							<b>{secs(p.load_s)} · {commas(Math.round(p.asks_per_open))}</b>
						</div>
					{/each}
					<p class="note">Seconds until the page showed, then how many things it asked Tower for each visit.</p>
				{:else}
					<p class="none">No page reported in this time. Pages report once a minute while they are open.</p>
				{/if}
			</section>

			<section class="pan">
				<h2>Downloads: sent to filed</h2>
				<div class="funnel">
					{#each funnel as f (f.label)}
						<div class="col"><b>{commas(f.n)}</b><i class={f.tone} style:height="{Math.max(4, (f.n / funnelTop) * 90)}px"></i><span>{f.label}</span></div>
					{/each}
				</div>
				<p class="note">"Turned down" means Harbor got the file but was not sure enough to file it, so it looks for another.</p>
			</section>
		</div>
	{/if}
</div>

<style>
	.hs { display: grid; gap: 16px; min-width: 0; padding: 0 0 64px; font: 400 var(--fs-2)/1.45 var(--font-ui); color: var(--text); }
	.tiles { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
	.tile { display: grid; gap: 4px; padding: 14px 16px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); }
	.tile span, .tile small { color: var(--text-muted); }
	.tile small { font-size: var(--fs-1); }
	.tile b { font: 600 var(--fs-5)/1.1 var(--font-ui); }
	.two { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; align-items: start; }
	.pan { padding: 14px 16px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); min-width: 0; }
	h2 { margin: 0 0 10px; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	h3 { margin: 14px 0 6px; font: 500 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); }
	.row { display: grid; grid-template-columns: minmax(0, 150px) minmax(0, 1fr) auto; gap: 10px; align-items: center; padding: 6px 0; border-top: 1px solid var(--line); }
	.nm { display: grid; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.nm small { font-size: var(--fs-1); color: var(--text-faint); }
	.nm small.warn { color: var(--harbor-amber); }
	.nm small.bad { color: var(--harbor-red); }
	.track { height: 8px; background: var(--surface-3); border-radius: var(--r-pill); overflow: hidden; }
	.track i { display: block; height: 100%; background: var(--harbor-mint); }
	.track i.warn { background: var(--harbor-amber); }
	.track i.bad { background: var(--harbor-red); }
	.row b { font-weight: 500; text-align: right; white-space: nowrap; }
	.note, .none { margin: 8px 0 0; font-size: var(--fs-1); color: var(--text-faint); }
	.none { font-size: var(--fs-2); }
	.funnel { display: flex; gap: 8px; align-items: flex-end; min-height: 130px; }
	.col { flex: 1; min-width: 0; display: grid; justify-items: stretch; text-align: center; gap: 4px; }
	.col b { font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.col i { display: block; background: var(--harbor-sky); border-radius: var(--r-s) var(--r-s) 0 0; }
	.col i.warn { background: var(--harbor-amber); }
	.col span { font-size: var(--fs-1); color: var(--text-muted); }
	.btn { display: inline-flex; align-items: center; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	@media (max-width: 1100px) { .tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); } .two { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 560px) { .row { grid-template-columns: minmax(0, 1fr) auto; } .track { grid-column: 1 / -1; grid-row: 2; } }
</style>
