<!-- Harbor: the problem drawer on Downloads (redesign 3, part 4; Ben
     approved batch 5 on 2026-11-30). It tells the story of what Harbor tried
     in plain words, then offers three choices: Wait (Harbor tries again by
     itself), Choose a copy (pick one by hand) and Stop looking. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import type { EventPage, EventRecord } from '#lib/core/types.ts';
	import HarborGlyph from './HarborGlyph.svelte';
	import { STORY_QUERY, clockWords, epShort, storyOf, waitWords, type ProblemItem } from './activity.ts';

	let {
		problem = $bindable(null),
		onwait,
		onchanged
	}: {
		problem?: ProblemItem | null;
		/** Wait: hide it from Problems until Harbor's next try. */
		onwait?: (p: ProblemItem) => void;
		onchanged?: () => void;
	} = $props();

	let open = $state(false);
	let events = $state<EventRecord[]>([]);
	let loading = $state(false);
	let busy = $state(false);
	const now = new Date();

	$effect(() => {
		open = !!problem;
		if (problem) void loadStory(problem);
	});

	async function loadStory(p: ProblemItem) {
		events = [];
		if (!p.titleId) return;
		loading = true;
		try {
			const from = new Date(Date.now() - 4 * 86_400_000).toISOString().slice(0, 10);
			const r = await api.get<EventPage>(`/events?title=${p.titleId}&kind=${STORY_QUERY}&from=${from}&limit=60`);
			// Keep this episode's own lines (and the show's season packs) when it is one: same last number.
			const want = /(\d+)\D*$/.exec(p.what.split(',')[0] ?? '')?.[1];
			events = (r.events ?? []).filter((e) => !want || !e.episode || /(\d+)\D*$/.exec(epShort(e.episode))?.[1] === want);
		} catch {
			events = [];
		} finally {
			loading = false;
		}
	}

	const story = $derived(problem ? storyOf(events, problem, now) : []);
	const chooseHref = $derived(problem?.titleId ? to(`/library/${problem.titleId}?tab=library`) : to('/library'));
	const isMovie = $derived(problem?.kind === 'movie');
	const stopLine = $derived(
		problem?.decision
			? 'Harbor stops looking for it. Turn it back on from its page any time.'
			: isMovie
				? 'Removes it from Downloads, blocks this copy and stops following the movie.'
				: 'Removes it from Downloads and blocks this copy.'
	);
	const who = $derived((problem?.who ?? '').split(/[,;]/)[0].trim());

	function close() {
		problem = null;
	}

	function wait() {
		if (!problem) return;
		onwait?.(problem);
		toasts.push('OK. Harbor keeps trying by itself.', 'ok');
		close();
	}

	async function stop() {
		const p = problem;
		if (!p || busy) return;
		busy = true;
		try {
			if (p.decision) {
				await api.post(`/needs-decision/${p.slotId}/decide`, { action: 'stop' });
			} else if (p.downloadId) {
				await api.post(`/downloads/${p.downloadId}/remove`, { delete_files: true, turn_down: true, search_again: false });
				if (isMovie && p.titleId) await api.put(`/titles/${p.titleId}`, { keep_up_to_date: false });
			}
			toasts.push(`Harbor stopped looking for ${p.name}${p.what ? ` ${p.what}` : ''}.`, 'ok');
			close();
			onchanged?.();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: message(e) });
		} finally {
			busy = false;
		}
	}
</script>

<Sheet bind:open title={problem ? `${problem.name}${problem.what ? ` · ${problem.what}` : ''}` : 'Problem'} hideTitle placement="right" size="md" onclose={close}>
	{#if problem}
		<div class="pd" data-testid="harbor-problem-drawer">
			<header class="pd-head">
				{#if problem.art}<img src={sized(problem.art, 'poster', 154)} alt="" />{:else}<span class="pd-blank"></span>{/if}
				<div>
					<h2>{problem.name}{problem.what ? ` · ${problem.what}` : ''}</h2>
					<p class="bad">{problem.reason.charAt(0).toUpperCase() + problem.reason.slice(1)}</p>
				</div>
			</header>

			<section>
				<h3>What Harbor tried</h3>
				{#if loading}
					<p class="muted">Reading what happened…</p>
				{:else}
					<ul class="pd-story">
						{#each story as l, i (i)}
							<li class={l.tone}><i></i><span>{l.text}</span><time>{l.tone === 'next' ? 'Next' : l.at ? clockWords(new Date(l.at)) : ''}</time></li>
						{/each}
					</ul>
				{/if}
			</section>

			<section>
				<h3>What you can do</h3>
				<div class="pd-choice">
					<div><b>Wait</b><span>{waitWords(problem.retryAt, now)}</span></div>
					<button type="button" class="btn primary" onclick={wait} data-testid="harbor-problem-wait">OK, wait</button>
				</div>
				<div class="pd-choice">
					<div><b>Choose a copy</b><span>See every copy found and pick one yourself.</span></div>
					<a class="btn" href={chooseHref} onclick={close}><HarborGlyph name="hand" size={16} />Choose</a>
				</div>
				<div class="pd-choice">
					<div><b>Stop looking</b><span>{stopLine}{who ? ` ${who} is told in Glowfin.` : ''}</span></div>
					<button type="button" class="btn stop" disabled={busy} onclick={() => void stop()} data-testid="harbor-problem-stop">{busy ? 'Stopping…' : 'Stop'}</button>
				</div>
			</section>
			<button type="button" class="pd-x" aria-label="Close" onclick={close}><Icon name="x" size={20} /></button>
		</div>
	{/if}
</Sheet>

<style>
	.pd { position: relative; display: grid; gap: 22px; padding: 4px 2px 24px; font-family: var(--font-ui); color: var(--text); }
	.pd-head { display: flex; gap: 16px; align-items: center; padding-right: 36px; padding-bottom: 18px; border-bottom: 1px solid var(--line); }
	.pd-head img, .pd-blank { width: 60px; height: 88px; border-radius: var(--r-s); object-fit: cover; flex: none; background: var(--surface-3); }
	.pd-head h2 { margin: 0 0 4px; font: 600 var(--fs-4)/1.25 var(--font-ui); }
	.bad { margin: 0; color: var(--fail-text); font-size: var(--fs-3); }
	.muted { color: var(--text-muted); }
	h3 { margin: 0 0 12px; color: var(--text-faint); font: 600 var(--fs-1)/1 var(--font-ui); letter-spacing: 0.12em; text-transform: uppercase; }
	.pd-story { list-style: none; margin: 0; padding: 0; display: grid; gap: 14px; }
	.pd-story li { display: grid; grid-template-columns: 10px 1fr auto; gap: 14px; align-items: start; font-size: var(--fs-3); line-height: 1.45; }
	.pd-story i { width: 8px; height: 8px; border-radius: 50%; margin-top: 7px; background: var(--text-faint); }
	.pd-story li.info i { background: var(--info); }
	.pd-story li.fail i { background: var(--fail); }
	.pd-story li.ok i { background: var(--ok); }
	.pd-story time { color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; }
	.pd-choice { display: flex; align-items: center; gap: 14px; padding: 14px 18px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); margin-bottom: 10px; }
	.pd-choice div { flex: 1; display: grid; gap: 3px; min-width: 0; }
	.pd-choice b { font-weight: 600; font-size: var(--fs-3); }
	.pd-choice span { color: var(--text-muted); font-size: var(--fs-2); line-height: 1.4; }
	.btn { display: inline-flex; align-items: center; gap: 6px; height: 38px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-3); }
	.btn.primary { background: var(--accent-fill); border-color: transparent; color: var(--accent-ink); font-weight: 600; }
	.btn.stop { color: var(--fail-text); background: transparent; }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn:focus-visible, .pd-x:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.pd-x { position: absolute; top: 0; right: 0; width: 36px; height: 36px; display: grid; place-items: center; border: 0; background: transparent; color: var(--text-muted); border-radius: var(--r-b); cursor: pointer; }
	.pd-x:hover { color: var(--text); background: var(--surface-2); }
</style>
