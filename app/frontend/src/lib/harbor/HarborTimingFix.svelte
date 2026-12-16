<!-- Harbor: Fix the timing (redesign 3 subtitle manager; Ben 2026-11-30).
     Harbor listens to the audio and lines the subtitle up with the voices by
     itself. If it is still off, nudge it by tenths of a second, put the old
     timing back, or find a different subtitle. The strip shows 20 seconds:
     talking in the audio on top, the subtitle's lines below, so you can see
     them line up. Only subtitles Harbor added can be moved; the old timing is
     kept for 7 days. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { movedLine, offsetLabel, shiftBars, type VoiceMatch } from './subtitles.ts';

	let {
		open = $bindable(false),
		subtitleId,
		heading,
		hasOld = false,
		watchOnly = false,
		ondone,
		onfindother
	}: {
		open?: boolean;
		subtitleId: number | null;
		heading: string;
		hasOld?: boolean;
		watchOnly?: boolean;
		ondone?: () => void;
		onfindother?: () => void;
	} = $props();

	let match = $state<VoiceMatch | null>(null);
	let listening = $state(false);
	let failed = $state('');
	let offset = $state(0); // ms, what Save writes
	let busy = $state('');
	let loadedFor = 0;

	async function listen(id: number) {
		listening = true;
		failed = '';
		match = null;
		offset = 0;
		try {
			match = await api.post<VoiceMatch>(`/harbor/subtitles/${id}/voices`, {});
			offset = match.fix.offset_ms;
		} catch (e) {
			failed = message(e);
		} finally {
			listening = false;
		}
	}
	$effect(() => {
		if (open && subtitleId && loadedFor !== subtitleId) {
			loadedFor = subtitleId;
			void listen(subtitleId);
		}
		if (!open) loadedFor = 0;
	});

	const fps = $derived(match?.fix.from_fps ? { from_fps: match.fix.from_fps, to_fps: match.fix.to_fps } : null);
	const changed = $derived(offset !== 0 || !!fps);
	// The line bars move with the nudges, from the suggested fix.
	const lineBars = $derived(match?.view ? shiftBars(match.view.fixed, offset - match.fix.offset_ms) : []);

	async function save() {
		if (!subtitleId || !changed) return;
		busy = 'save';
		try {
			await api.post(`/subtitles/${subtitleId}/sync`, { ...(offset ? { offset_ms: offset } : {}), ...(fps ?? {}) });
			toasts.push(`Saved. ${movedLine(offset)} The old timing is kept for 7 days.`, 'ok');
			open = false;
			ondone?.();
		} catch (e) {
			toasts.push('Harbor could not move the lines.', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}
	async function putBack() {
		if (!subtitleId) return;
		busy = 'back';
		try {
			await api.post(`/harbor/subtitles/${subtitleId}/undo-timing`, {});
			toasts.push('The old timing is back.', 'ok');
			open = false;
			ondone?.();
		} catch (e) {
			toasts.push('Harbor could not put the old timing back.', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}
	async function findOther() {
		if (!subtitleId) return;
		busy = 'other';
		try {
			await api.post(`/subtitles/${subtitleId}/turn-down`, { reason: 'timing could not be fixed' });
			toasts.push('Turned down. Harbor never uses that one again and is looking for another.', 'ok');
			open = false;
			onfindother?.();
			ondone?.();
		} catch (e) {
			toasts.push('Harbor could not turn it down.', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}
	const nudge = (ms: number) => (offset = Math.max(-600000, Math.min(600000, offset + ms)));
</script>

<Sheet bind:open title="Fix the timing" description={heading} placement="right" size="lg">
	<div class="tf" data-testid="harbor-timing-fix">
		{#if listening}
			<p class="tf-wait"><span class="spin" aria-hidden="true"></span>Harbor is listening to the voices in the audio. This takes about half a minute.</p>
		{:else if failed}
			<div class="tf-wait"><p>Harbor could not listen to this one: {failed}</p><button type="button" class="btn" onclick={() => subtitleId && void listen(subtitleId)}>Try again</button></div>
		{:else if match}
			{#if match.view}
				<div class="pic" style:background-image={match.view.picture ? `url(${match.view.picture})` : undefined}>
					{#if match.view.line}<span class="said">{match.view.line}</span>{/if}
				</div>
				<div class="bars" aria-hidden="true">
					<div class="row speech">{#each match.view.speech as v, i (i)}<i style:--h={0.25 + v * 0.75} class:on={v > 0.4}></i>{/each}</div>
					<div class="row lines">{#each lineBars as v, i (i)}<i style:--h={v > 0.4 ? 1 : 0.2} class:on={v > 0.4}></i>{/each}</div>
				</div>
				<div class="legend"><span>Speech in the audio</span><span>Subtitle lines</span></div>
			{/if}
			<div class="found" class:sure={match.sure}>
				<b>{match.words}</b>
				{#if match.sure && !match.fits}<small>{movedLine(match.fix.offset_ms)} The old version is kept for 7 days.</small>{/if}
			</div>
			{#if watchOnly}<p class="tf-note">Harbor is only watching your media folder for now, so it can listen but saves nothing until the switch-over.</p>{/if}
			<div class="nudge">
				<button type="button" class="btn sm" onclick={() => nudge(-500)}>-0.5 s</button>
				<button type="button" class="btn sm" onclick={() => nudge(-100)}>-0.1 s</button>
				<b class="now">{offsetLabel(offset)}</b>
				<button type="button" class="btn sm" onclick={() => nudge(100)}>+0.1 s</button>
				<button type="button" class="btn sm" onclick={() => nudge(500)}>+0.5 s</button>
			</div>
			<p class="hint">Minus moves the lines earlier, plus moves them later.</p>
			<div class="acts">
				<button type="button" class="btn primary" disabled={!changed || !!busy || watchOnly} onclick={() => void save()}>{busy === 'save' ? 'Saving…' : 'Save'}</button>
				{#if hasOld}<button type="button" class="btn" disabled={!!busy || watchOnly} onclick={() => void putBack()}>Put the old timing back</button>{/if}
				<span class="grow"></span>
				<button type="button" class="btn ghost" disabled={!!busy || watchOnly} onclick={() => void findOther()}>Find a different one</button>
			</div>
		{/if}
	</div>
</Sheet>

<style>
	.tf { display: grid; gap: 14px; font: 400 var(--fs-2)/1.45 var(--font-ui); color: var(--text); }
	.tf-wait { display: grid; gap: 10px; justify-items: start; color: var(--text-muted); margin: 18px 0; }
	.tf-note { margin: 0; color: var(--text-muted); font-size: var(--fs-2); }
	.pic { position: relative; aspect-ratio: 16 / 7; border-radius: var(--r-c); background: #1d1530 center / cover no-repeat; display: grid; align-items: end; justify-items: center; padding: 16px; overflow: hidden; }
	.said { padding: 6px 14px; border-radius: var(--r-s); background: rgb(0 0 0 / 72%); color: #fff; font: 500 var(--fs-4)/1.3 var(--font-ui); text-align: center; }
	.bars { display: grid; gap: 4px; }
	.row { display: flex; align-items: center; gap: 2px; height: 34px; }
	.row i { flex: 1; height: calc(var(--h) * 100%); border-radius: var(--r-s); background: #3a4f6e; }
	.row.speech i.on { background: #ffd45a; }
	.row.lines i.on { background: var(--accent); }
	.legend { display: flex; justify-content: space-between; color: var(--text-muted); font-size: var(--fs-2); }
	.found { display: grid; gap: 3px; padding: 12px 16px; border: 1px solid var(--line-strong); border-radius: var(--r-c); }
	.found.sure { border-color: var(--accent); }
	.found small { color: var(--text-muted); font-size: var(--fs-2); }
	.nudge { display: flex; align-items: center; gap: 8px; }
	.now { flex: 1; text-align: center; font: 600 var(--fs-3)/1 var(--font-ui); font-variant-numeric: tabular-nums; }
	.hint { margin: -6px 0 0; color: var(--text-faint); font-size: var(--fs-2); }
	.acts { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
	.grow { flex: 1; }
	.btn { display: inline-flex; align-items: center; gap: 7px; height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; white-space: nowrap; }
	.btn.sm { height: 36px; padding: 0 12px; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn.ghost { border-color: transparent; }
	.btn:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.spin { display: inline-block; width: 14px; height: 14px; margin-right: 8px; border: 2px solid var(--line-strong); border-top-color: var(--accent); border-radius: 50%; animation: spin 0.8s linear infinite; vertical-align: -2px; }
	@keyframes spin { to { transform: rotate(360deg); } }
	@media (prefers-reduced-motion: reduce) { .spin { animation: none; } }
</style>
