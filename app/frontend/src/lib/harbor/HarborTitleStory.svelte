<!-- On a title's About tab: "How it got here", the same line of stops a
     request travels, and "What you have", the files in plain words (picture,
     size, sound, subtitles) instead of codes like "x265 DDP5.1". -->
<script lang="ts">
	import { api } from '#lib/core/api.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { EventPage, EventRecord, TitleView } from '#lib/core/types.ts';
	import { sizeShort } from './activity.ts';
	import { STORY_KINDS, fileHeadline, fileLines, lookingLine, storySteps, type FileFacts, type MovieMore } from './title.ts';

	let { title }: { title: TitleView } = $props();

	const manage = $derived(session.can('manage_library') && !session.kid);
	let events = $state<EventRecord[]>([]);
	let files = $state<FileFacts | null>(null);
	// Movies (redesign 3, part 2): the file's story and its extras.
	let more = $state<MovieMore | null>(null);
	$effect(() => {
		const id = title.id;
		let live = true;
		events = [];
		files = null;
		more = null;
		if (manage && title.kind === 'movie') api.get<MovieMore>(`/harbor/title-more?title=${id}`).then((r) => live && (more = r), () => {});
		if (manage) {
			api.get<EventPage>(`/events?title=${id}&kind=${STORY_KINDS.join(',')}&limit=200`).then(
				(r) => live && (events = r.events ?? []),
				() => {}
			);
		}
		api.get<FileFacts>(`/harbor/title-files?title=${id}`).then(
			(r) => live && (files = r),
			() => {}
		);
		return () => (live = false);
	});

	const dl = $derived(title.slots.find((s) => s.download?.active)?.download);
	const onDisk = $derived(title.kind === 'show' ? (title.show?.in_library ?? 0) > 0 : title.slots.some((s) => !!s.file));
	const moving = $derived(!!dl || (title.show?.downloading ?? 0) > 0);
	const steps = $derived(
		storySteps({
			kind: title.kind,
			asks: title.asks,
			events,
			addedAt: title.added_at,
			onDisk,
			moving,
			progress: dl?.progress,
			resolution: files?.resolution,
			sizeEach: files?.size_each,
			me: session.s.name
		})
	);
	const lines = $derived(fileLines(files, title.kind));
	const head = $derived(fileHeadline(files, title.kind));
	const look = $derived(more ? lookingLine(more.looking) : null);
	const from = $derived(more ? [more.group, more.origin === 'adopted' ? 'was already in the folder' : more.origin === 'imported' ? 'got by Harbor' : ''].filter(Boolean).join(', ') : '');
</script>

<section class="hst" class:one={!lines.length}>
	<div class="hb-deck" data-testid="harbor-title-story">
		<div class="hb-dh"><h2>How it got here</h2></div>
		<ol style:--n={steps.length}>
			{#each steps as s, i (s.key)}
				<li class:done={s.done} class:here={!s.done && (i === 0 || steps[i - 1].done)} style:--p={dl && s.key === 'downloaded' ? `${Math.round(dl.progress * 100)}%` : undefined}><b>{s.name}</b><small>{s.sub}</small></li>
			{/each}
		</ol>
		{#if look}<p class="look">{look.text}</p>{/if}
	</div>

	{#if lines.length}
		<div class="hb-deck" data-testid="harbor-title-files">
			<div class="hb-dh"><h2>What you have</h2>{#if head}<span>{head}</span>{/if}</div>
			<dl>
				{#each lines as l (l.key)}<div><dt>{l.label}</dt><dd>{l.value}</dd></div>{/each}
				{#if from}<div><dt>From</dt><dd title={more?.release}>{from}</dd></div>{/if}
				{#if more?.extras.length}<div data-testid="harbor-title-extras"><dt>Extras</dt><dd>{#each more.extras as x, i (i)}<span>{x.name} <small>{[sizeShort(x.size), x.from].filter(Boolean).join(', ')}</small></span>{/each}</dd></div>{/if}
				{#if more?.path}<div><dt>File</dt><dd class="path">{more.path}</dd></div>{/if}
			</dl>
		</div>
	{/if}
</section>

<style>
	.hst { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr); gap: 16px; align-items: start; font-family: var(--font-ui); }
	.hst.one { grid-template-columns: minmax(0, 1fr); }
	.hb-dh span { color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	/* The same line of stops a request travels on Requests. */
	ol { display: grid; grid-template-columns: repeat(var(--n), minmax(0, 1fr)); margin: 6px 0 4px; padding: 0; list-style: none; }
	li { position: relative; padding: 24px 12px 0 0; color: var(--text-muted); overflow-wrap: anywhere; }
	li::before { content: ''; position: absolute; top: 3px; left: 0; z-index: 1; width: 12px; height: 12px; border-radius: 50%; background: var(--surface-3); }
	li::after { content: ''; position: absolute; top: 8px; left: 12px; right: 0; height: 2px; background: var(--line); }
	li:last-child::after { display: none; }
	li.done::before { background: var(--accent); }
	li.done:has(+ .done)::after { background: var(--accent); }
	li.done:has(+ .here)::after { background: linear-gradient(to right, var(--accent) 50%, var(--line) 0); }
	li.here::before { background: var(--accent); box-shadow: 0 0 0 4px var(--accent-soft); }
	li b { display: block; color: var(--text); font: 500 var(--fs-2)/1.35 var(--font-ui); }
	li:not(.done, .here) b { color: var(--text-muted); font-weight: 400; }
	li small { display: block; margin-top: 2px; font: 400 var(--fs-2)/1.35 var(--font-ui); }
	.look { margin: 16px 0 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	dl { display: grid; margin: 0; }
	dl div { display: grid; grid-template-columns: 92px minmax(0, 1fr); gap: 12px; padding: 7px 0; }
	dt { color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	dd { margin: 0; color: var(--text); font: 400 var(--fs-2)/1.45 var(--font-ui); overflow-wrap: anywhere; }
	dd span { display: block; }
	dd small, .path { color: var(--text-muted); font: inherit; }
	@media (max-width: 1100px) { .hst { grid-template-columns: minmax(0, 1fr); } }
	@media (max-width: 600px) {
		/* On a phone the line runs down the screen. */
		ol { grid-template-columns: minmax(0, 1fr); }
		li { padding: 0 0 16px 28px; }
		li:last-child { padding-bottom: 0; }
		li::after { top: 15px; bottom: -3px; left: 5px; right: auto; width: 2px; height: auto; }
		li.done:has(+ .here)::after { background: var(--line); }
	}
</style>
