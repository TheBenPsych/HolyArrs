<!-- Harbor: the drawer behind "Choose a copy" (redesign 4, R4 + R6, picked by
     Ben 2026-12-21; first built for Downloads in redesign 3). It opens on Home
     and on Downloads. On top the title and what went wrong, then the copies
     Harbor found, the ones that passed its checks first, each with one button;
     under them Keep looking and Stop looking, and the story of what Harbor
     tried. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import type { ReleasePage, ReleaseView } from '#lib/core/types.ts';
	import HarborStory from './HarborStory.svelte';
	import HarborTide from './HarborTide.svelte';
	import { copyWords, sizeShort, waitWords, whyNot, type ProblemItem } from './activity.ts';
	import type { createFixes } from './fixes.svelte.ts';

	let { problem = $bindable(null), fixes }: { problem?: ProblemItem | null; fixes: ReturnType<typeof createFixes> } = $props();

	const FIRST = 6;
	let open = $state(false);
	let copies = $state<ReleaseView[] | null>(null);
	let total = $state(0);
	let failed = $state(false);
	let shown = $state<ProblemItem | null>(null);

	$effect(() => {
		open = !!problem;
		if (problem) {
			shown = problem;
			void loadCopies(problem);
		}
	});

	async function loadCopies(p: ProblemItem) {
		copies = null;
		failed = false;
		total = 0;
		if (!p.titleId) return void (copies = []);
		try {
			const r = await api.get<ReleasePage>(`/titles/${p.titleId}/releases?${p.slotId ? `slot_id=${p.slotId}&` : ''}limit=${FIRST}&offset=0`);
			if (shown?.key !== p.key) return;
			copies = r.releases ?? [];
			total = r.total ?? copies.length;
		} catch {
			if (shown?.key !== p.key) return;
			copies = [];
			failed = true;
		}
	}

	const now = $derived(shown ? new Date() : new Date(0));
	const allHref = $derived(shown?.titleId ? to(`/library/${shown.titleId}?tab=library`) : to('/library'));
	const who = $derived((shown?.who ?? '').split(/[,;]/)[0].trim());
	const stopLine = $derived(
		shown?.decision
			? 'Angler stops looking for it. Turn it back on from its page any time.'
			: shown?.kind === 'movie'
				? 'Removes the download, blocks this copy and stops following the movie.'
				: 'Removes the download and blocks this copy.'
	);

	/** Closes first, so the page is seen when its row goes and Undo shows. */
	function done(run: (p: ProblemItem) => void) {
		const p = shown;
		problem = null;
		if (p) run(p);
	}
</script>

<Sheet bind:open title={shown ? `${shown.name}${shown.what ? `, ${shown.what}` : ''}` : 'Choose a copy'} hideTitle placement="right" size="md" onclose={() => (problem = null)}>
	{#if shown}
		{@const p = shown}
		<div class="pd" data-testid="harbor-problem-drawer">
			<header>
				<span class="pic"><HarborTide src={p.art} name={p.name} dim width={92} /></span>
				<div>
					<h2>{p.name} {#if p.what}<span>{p.what}</span>{/if}</h2>
					<p class="bad">{p.reason.charAt(0).toUpperCase() + p.reason.slice(1)}</p>
				</div>
				<button type="button" class="hb-ib x" aria-label="Close" onclick={() => (problem = null)}><Icon name="x" size={20} /></button>
			</header>

			<section>
				<h3>Copies Angler found</h3>
				{#if copies === null}
					<p class="soft">Reading what was found…</p>
				{:else if !copies.length}
					<p class="soft">{failed ? 'Angler could not read the list of copies just now.' : 'None yet. Angler keeps every copy it finds here.'}</p>
				{:else}
					<ul class="copies" data-testid="harbor-copies">
						{#each copies as r (r.id)}
							{@const no = whyNot(r)}
							<li>
								<div>
									<b>{copyWords(r)}</b>
									<small>{[sizeShort(r.size), r.source_name, r.seeders != null ? `${r.seeders} sharing it` : ''].filter(Boolean).join(', ')}</small>
									<small class:bad={!!no} class:ok={!no}>{no || 'Passed every check'}</small>
									<small class="file">{r.name}</small>
								</div>
								<button type="button" class="hb-btn" class:y={!no} onclick={() => done((x) => fixes.pick(x, r))}>{no ? 'Get it anyway' : 'Get this one'}</button>
							</li>
						{/each}
					</ul>
				{/if}
				<a class="all" href={allHref} onclick={() => (problem = null)}>{total > (copies?.length ?? 0) ? `See all ${total} copies` : 'Look for more copies on its page'}</a>
			</section>

			<section class="ways">
				<div class="hb-row">
					<div class="g"><b>Keep looking</b><small>{waitWords(p.retryAt, now)}</small></div>
					<button type="button" class="hb-btn" onclick={() => done(fixes.wait)} data-testid="harbor-problem-wait">Keep looking</button>
				</div>
				<div class="hb-row">
					<div class="g"><b>Stop looking</b><small>{stopLine}{who ? ` ${who} is told in Glowfin.` : ''}</small></div>
					<button type="button" class="hb-btn stop" onclick={() => done(fixes.stop)} data-testid="harbor-problem-stop">Stop</button>
				</div>
			</section>

			<section>
				<h3>What Angler tried</h3>
				<HarborStory {p} />
			</section>
		</div>
	{/if}
</Sheet>

<style>
	.pd { display: grid; grid-template-columns: minmax(0, 1fr); gap: 26px; padding: 4px 2px 24px; font-family: var(--font-ui); color: var(--text); }
	header { display: flex; gap: 18px; align-items: flex-start; }
	header > div { flex: 1; min-width: 0; padding-top: 4px; }
	.pic { width: 84px; flex: none; }
	h2 { margin: 0 0 4px; font: 500 var(--fs-4)/1.25 var(--font-ui); overflow-wrap: anywhere; }
	h2 span { color: var(--text-muted); font-weight: 400; }
	h3 { margin: 0 0 6px; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	p { margin: 0; font-size: var(--fs-2); line-height: 1.45; }
	.bad { color: var(--fail-text); }
	.ok { color: var(--ok-text); }
	.soft { color: var(--text-muted); }
	.copies { list-style: none; margin: 0; padding: 0; }
	.copies li { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 14px; padding: 14px 0; }
	.copies li + li { border-top: 1px solid var(--line); }
	.copies li > div { flex: 1 1 220px; min-width: 0; }
	.copies b { font-weight: 500; font-size: var(--fs-3); }
	.copies small { display: block; margin-top: 2px; font-size: var(--fs-2); line-height: 1.4; }
	.copies small:not(.bad, .ok) { color: var(--text-muted); }
	.copies .file { font-size: var(--fs-1); overflow-wrap: anywhere; }
	.all { color: var(--accent-text); font-size: var(--fs-2); }
	.ways { border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); }
	.stop { color: var(--fail-text); }
</style>
