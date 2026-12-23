<!-- Harbor's Tower: today's jobs as one line from midnight to midnight, with a
     dot for each run (what already ran, what is running and what runs next)
     and "Now". Jobs that run more often than every hour are listed
     under the line. Design: harbor-11 idea "jobline". -->
<script lang="ts">
	import type { ScheduleRow } from '#lib/health/index.ts';
	import { clock, dayLine, labelRows } from './tower-bold.ts';

	let { schedules, now }: { schedules: ScheduleRow[]; now: number } = $props();

	const line = $derived(dayLine(schedules, now));
	const rows = $derived(labelRows(line.points.map((p) => p.x), line.now));
	// Labels sit above or below the line (labelRows), so close dots do not cover each other.
	const HOURS = [0, 6, 12, 18];
	const word = { done: 'Ran', next: 'Runs', fail: 'Failed', now: 'Running now' } as const;
</script>

<section class="hb-deck day" aria-label="Today's jobs" data-testid="tower-day-line">
	<div class="scroll">
		<div class="track" role="list">
			<span class="rail" aria-hidden="true"><i style:width="{line.now * 100}%"></i></span>
			{#each HOURS as h (h)}<span class="hour" class:first={h === 0} aria-hidden="true" style:left="{(h / 24) * 100}%">{clock(new Date(new Date(now).setHours(h, 0, 0, 0)).getTime())}</span>{/each}
			<span class="now" style:left="{line.now * 100}%" aria-hidden="true">Now</span>
			{#each line.points as p, i (p.kind + p.at)}
				<span class="pt {p.state}" class:low={rows[i] === 'down'} class:mute={rows[i] === 'none'} role="listitem" style:left="{p.x * 100}%" title="{word[p.state]}: {p.name}, {p.time}">
					<i aria-hidden="true"></i>
					<span class="pl" aria-hidden="true"><b>{p.name}</b>{p.time}</span>
					<span class="sr-only">{word[p.state]}: {p.name} at {p.time}</span>
				</span>
			{/each}
		</div>
	</div>
	{#if line.often.length}
		<p class="often">All day long: {#each line.often as o, i (o.kind)}{i ? ', ' : ''}<span class={o.state}>{o.name} {o.every}</span>{/each}.</p>
	{/if}
</section>

<style>
	.day { overflow: hidden; }
	/* The line scrolls sideways on narrow screens instead of squeezing the names together. */
	.scroll { overflow-x: auto; margin: 0 -20px; padding: 0 20px; scrollbar-width: none; }
	@media (max-width: 1100px) { .scroll { mask-image: linear-gradient(to left, transparent, black 56px); } }
	.track { position: relative; min-width: 920px; height: 150px; margin: 0 50px 0 4px; }
	.rail { position: absolute; inset: 62px 0 auto; height: 6px; border-radius: var(--r-s); background: var(--surface-3); overflow: hidden; }
	.rail i { display: block; height: 100%; background: var(--ok); }
	.hour { position: absolute; top: 130px; transform: translateX(-50%); color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); white-space: nowrap; }
	.hour.first { transform: none; }
	.now { position: absolute; top: 34px; transform: translateX(-50%); color: var(--accent-text); font: 500 var(--fs-2)/1 var(--font-ui); z-index: 2; }
	.now::after { content: ''; position: absolute; left: 50%; top: 18px; height: 22px; border-left: 2px solid var(--text); }
	.pt { position: absolute; top: 57px; transform: translateX(-50%); display: grid; justify-items: center; width: 110px; z-index: 1; }
	.pt i { box-sizing: border-box; width: 16px; height: 16px; border-radius: 50%; border: 3px solid var(--c, var(--text-muted)); background: var(--surface-1); }
	.pt.done i { background: var(--c); }
	.done, .pt.now { --c: var(--ok); }
	.fail { --c: var(--fail); }
	.pt.fail i { background: var(--fail); }
	.pl { position: absolute; bottom: 24px; display: grid; justify-items: center; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); text-align: center; }
	.pl b { max-width: 120px; overflow: hidden; text-overflow: ellipsis; color: var(--text); font-weight: 500; white-space: nowrap; }
	.low .pl { bottom: auto; top: 24px; }
	.mute .pl { display: none; }
	.pt.now { top: 57px; }
	.pt.now::after { content: none; }
	.often { margin: 14px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.often .fail { color: var(--fail-text); }
</style>
