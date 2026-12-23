<!-- A title opened in place on Discover (redesign 4, batch 2, Ben 2026-12-21).
     Pressing a cover opens this under its own line of covers, on a phone as a
     sheet from the bottom. It holds everything the old Add box asked, said as
     one plain sentence with the usual answers in it, how big it will be and
     what space is left. A title you already have, or that is on its way, says
     where it is and offers the one thing to do next. -->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to, detailPath } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { trailerClickSources } from '#lib/core/trailer/autoplay.svelte.ts';
	import { openTheater } from '#lib/core/trailer/theater.svelte.ts';
	import type { Video } from '#lib/core/trailer/trailer.ts';
	import { collectionLine } from './discover.ts';
	import { factLine, freeOf, notOutLine, seasonsLine, sizeLine, sizeOf, whatOf, type Cover, type Details, type State } from './finding.ts';
	import { finishAt, whenHere } from './finish.ts';
	import type { Getting } from './getting.svelte.ts';
	import { openInGlowfin } from './glowfin.ts';
	import { ago, clock } from './today.ts';

	let {
		cover,
		state: at,
		getting,
		now,
		sheet = false,
		onclose,
		onanswer
	}: {
		cover: Cover;
		state: State;
		getting: Getting;
		now: Date;
		/** On a phone: over the page, from the bottom. */
		sheet?: boolean;
		onclose: () => void;
		/** Says yes or no to its request. */
		onanswer: (askId: number, yes: boolean) => void;
	} = $props();

	const c = untrack(() => cover);
	/** A picture that will not load leaves the plain colour, not a broken sign. */
	const gone = (e: Event) => ((e.currentTarget as HTMLElement).hidden = true);
	const uid = $props.id();
	let box = $state<HTMLDialogElement>();
	let details = $state<Details | null>(null);
	let picked = $state<number[]>([]);
	let folderId = $state(0);
	let rulesId = $state(0);
	let whole = $state(false);
	let onlyNew = $state(false);
	let format = $state<'both' | 'ebook' | 'audiobook'>('both');
	let finding = $state(false);

	const titleId = $derived(cover.titleId ?? at.card?.titleId ?? getting.ids.get(c.key));
	const seasons = $derived((details?.seasons ?? []).filter((s) => s.number > 0));
	const numbers = $derived(seasons.map((s) => s.number));
	const others = $derived(c.kind === 'movie' && c.tmdb ? collectionLine(details?.collection, c.tmdb) : null);
	const waits = $derived(notOutLine(c, details, now));
	const folders = $derived(getting.foldersOf(c));
	const rules = $derived(getting.rulesOf(c));
	const plan = $derived(c.kind === 'show' ? whatOf(numbers, picked) : 'all');
	const size = $derived(sizeLine(sizeOf(c, details, plan === 'all' ? 'all' : picked, getting.sizes, whole ? (others?.missing.length ?? 0) : 0), getting.manager ? freeOf(getting.folders, folderId) : null));
	const wide = $derived(c.wide || details?.backdrop || details?.backdrops?.[0]);
	const more = $derived(titleId ? to(`/library/${titleId}`) : (c.kind === 'movie' || c.kind === 'show') && c.tmdb ? to(detailPath(c.kind, c.tmdb)) : c.bookId ? to(`/books/${c.bookId}`) : '');
	const lands = $derived(at.card?.at && at.at === 'here' ? new Date(at.card.at) : at.card && at.at === 'coming' ? finishAt([at.card], now) : null);
	const placeName = (f: { label: string; path: string }) => f.label || f.path.split('/').filter(Boolean).at(-1) || f.path;

	onMount(() => {
		void getting.ready().then(() => ({ folderId, rulesId } = getting.usualOf(c)));
		if ((c.kind === 'movie' || c.kind === 'show') && c.tmdb) {
			void api.get<Details>(`/metadata/${c.kind}/${c.tmdb}`).then(
				(d) => {
					details = d;
					picked = (d.seasons ?? []).filter((s) => s.number > 0).map((s) => s.number);
				},
				() => {}
			);
		}
		if (sheet) box?.showModal();
	});

	function toggle(n: number) {
		picked = picked.includes(n) ? picked.filter((x) => x !== n) : [...picked, n];
	}
	function getIt() {
		void getting.get(c, { folderId, rulesId, what: c.kind === 'artist' ? (onlyNew ? 'future' : 'all') : plan, picked, also: whole ? (others?.missing ?? []) : [], format });
	}
	async function trailer(e: MouseEvent) {
		if ((c.kind !== 'movie' && c.kind !== 'show') || !c.tmdb || finding) return;
		const btn = e.currentTarget as HTMLElement;
		const r = btn.closest('.open')?.querySelector('.art')?.getBoundingClientRect();
		finding = true;
		try {
			const s = await trailerClickSources(c.kind, c.tmdb, details?.videos as Video[] | undefined);
			if (!s[0]) return void toasts.push(`No trailer for ${c.name}`, 'info');
			// The player sits on the page, under an open sheet.
			if (sheet) onclose();
			openTheater({ kind: c.kind, tmdb: c.tmdb, title: c.name, source: s[0], fallbacks: s.slice(1), time: 0, rect: r ? { left: r.left, top: r.top, width: r.width, height: r.height } : null, from: 'panel', returnTo: btn });
		} finally {
			finding = false;
		}
	}
	async function watch() {
		const why = titleId ? await openInGlowfin(titleId) : 'Glowfin does not have this one yet.';
		if (why) toasts.push(why, 'info');
	}
</script>

{#snippet inside()}
	<div class="txt">
		<h2 id="{uid}-t">{c.name}</h2>
		<p class="facts">{factLine(c, details)}</p>
		{#if details?.overview || c.story}<p class="story">{details?.overview || c.story}</p>{/if}

		{#if at.at === 'new'}
			{#if seasons.length}
				<div class="want">
					<span id="{uid}-s">Which seasons</span>
					<div class="seas" role="group" aria-labelledby="{uid}-s">
						{#each seasons as s (s.number)}
							<button type="button" aria-pressed={picked.includes(s.number)} onclick={() => toggle(s.number)}>Season {s.number}<small>{s.episode_count} {s.episode_count === 1 ? 'episode' : 'episodes'}</small></button>
						{/each}
					</div>
				</div>
			{/if}
			{#if c.kind === 'manga'}
				<p class="say">Angler gets every chapter it can find, and new ones when they come out.</p>
			{:else if c.kind === 'book'}
				<p class="say">Angler gets <select aria-label="To read or to listen to" bind:value={format}><option value="both">the ebook and the audiobook</option><option value="ebook">only the ebook</option><option value="audiobook">only the audiobook</option></select> and puts {format === 'both' ? 'them' : 'it'} with your books on Glowfin.</p>
			{:else if getting.manager}
				<p class="say">
					Angler gets {#if c.kind === 'artist'}<select aria-label="Which albums" value={onlyNew ? 'new' : 'all'} onchange={(e) => (onlyNew = e.currentTarget.value === 'new')}><option value="all">every album</option><option value="new">only new albums</option></select>{:else}it{/if}
					in <select aria-label="Picture quality rule" bind:value={rulesId}>{#each rules as r (r.id)}<option value={r.id}>{r.name}</option>{/each}</select>
					and puts it in {#if folderId === -1 || !folders.length}your {c.kind === 'artist' ? 'music' : c.kind === 'show' ? 'shows' : 'movies'} folder{:else}<select aria-label="Folder" bind:value={folderId}>{#each folders as f (f.id)}<option value={f.id}>{placeName(f)}</option>{/each}</select>{/if}.
					{#if c.kind === 'show'}{seasonsLine(numbers, picked)}{/if}
				</p>
			{:else if c.kind === 'show'}
				<p class="say">{seasonsLine(numbers, picked)}</p>
			{/if}
			{#if waits}<p class="size">{waits}</p>{:else if size}<p class="size" class:tight={size.tight}>{size.text}</p>{/if}
			{#if others}
				<label class="chk"><input type="checkbox" bind:checked={whole} /><i><Icon name="check" size={15} /></i>Also get the other {others.missing.length === 1 ? 'movie' : `${others.missing.length} movies`} in {others.name.replace(/ collection$/i, '')}</label>
			{/if}
			{#if getting.trouble}<p class="size tight">{getting.trouble}</p>{/if}
		{:else}
			<p class="say">
				{#if at.at === 'here'}{lands ? `On Glowfin since ${now.getTime() - lands.getTime() < 86_400_000 ? clock(lands) : lands.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}.` : `${at.words}.`}
				{:else if at.at === 'coming'}{at.words}{lands ? `, here by ${whenHere(lands, now)}` : ''}.
				{:else if at.at === 'trouble'}{at.card?.trouble}
				{:else if at.at === 'asked'}{at.card?.who ? `${at.card.who} asked ${ago(at.card.at, now)}.` : `${at.words}.`} {waits ?? ''}
				{:else}{waits ?? `${at.words}.${at.card?.nextLook ? ` Angler looks again at ${clock(new Date(at.card.nextLook))}.` : ''}`}{/if}
			</p>
		{/if}

		<div class="does">
			{#if at.at === 'new'}
				{#if getting.mayGet}<button type="button" class="hb-btn y" onclick={getIt} data-testid="discover-get"><Icon name="plus" size={18} />{!getting.manager && c.kind !== 'manga' && c.kind !== 'book' ? 'Ask for it' : waits ? 'Get it when it is out' : 'Get it'}</button>{/if}
			{:else if at.at === 'asked' && at.askId != null && session.can('approve')}
				<button type="button" class="hb-btn y" onclick={() => onanswer(at.askId!, true)}><Icon name="check" size={18} />Approve</button>
				<button type="button" class="hb-btn" onclick={() => onanswer(at.askId!, false)}>No</button>
			{:else if at.at === 'trouble' && titleId && getting.manager}
				<a class="hb-btn y" href={to(`/library/${titleId}?tab=library`)}>Choose a copy</a>
			{:else if at.at === 'here' && titleId && getting.manager && (c.kind === 'movie' || c.kind === 'show')}
				<button type="button" class="hb-btn y" onclick={() => void watch()}><Icon name="play" size={18} />Open in Glowfin</button>
			{:else if at.at === 'coming' || at.at === 'looking'}
				{#if getting.manager}<a class="hb-btn y" href={to('/downloads')}>See Downloads</a>{/if}
			{/if}
			{#if (c.kind === 'movie' || c.kind === 'show') && c.tmdb && details?.videos?.length}<button type="button" class="hb-btn" disabled={finding} onclick={trailer}><Icon name="play" size={18} />Trailer</button>{/if}
			{#if more}<a class="hb-btn q" href={more}>More about it</a>{:else if c.kind === 'manga'}<a class="hb-btn q" href={to('/library?kind=manga')}>Your manga</a>{/if}
		</div>
	</div>
	<div class="art" class:tall={!wide}>{#if wide}<img src={sized(wide, 'backdrop', 780)} alt="" onerror={gone} />{:else if c.art}<img src={c.kind === 'manga' || c.kind === 'book' ? c.art : sized(c.art, 'poster', 500)} alt="" onerror={gone} />{/if}</div>
	<button type="button" class="hb-ib cls" onclick={onclose} aria-label="Close"><Icon name="x" size={20} /></button>
{/snippet}

{#if sheet}
	<dialog bind:this={box} class="over" aria-labelledby="{uid}-t" onclose={onclose} onclick={(e) => e.target === box && onclose()} data-testid="discover-open">
		<div class="open">{@render inside()}</div>
	</dialog>
{:else}
	<section class="open" aria-labelledby="{uid}-t" data-testid="discover-open">{@render inside()}</section>
{/if}

<style>
	.open { position: relative; display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr); min-height: 330px; overflow: hidden; border-radius: var(--r-c); background: var(--surface-1); color: var(--text); font-family: var(--font-ui); }
	.txt { position: relative; z-index: 1; display: flex; flex-direction: column; align-items: flex-start; padding: 26px 10px 24px 28px; }
	h2 { margin: 0; font: 500 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; text-wrap: balance; }
	p { margin: 0; max-width: 62ch; font: 400 var(--fs-3)/1.55 var(--font-ui); }
	.facts { min-height: 1.5em; margin-top: 5px; color: var(--text-muted); font-size: var(--fs-2); }
	.story { margin-top: 10px; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 4; line-clamp: 4; overflow: hidden; }
	.want { width: 100%; margin-top: 16px; }
	.want > span { display: block; margin-bottom: 7px; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	.seas { display: flex; flex-wrap: wrap; gap: 6px; max-height: 208px; overflow-y: auto; }
	.seas button { min-height: 46px; padding: 5px 13px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); font: 400 var(--fs-2)/1.25 var(--font-ui); text-align: center; cursor: pointer; }
	.seas small { display: block; font-size: var(--fs-1); }
	.seas button[aria-pressed='true'] { background: var(--accent-soft); color: var(--text); }
	.seas button:hover { color: var(--text); }
	.say { margin-top: 16px; line-height: 1.75; }
	.say select { appearance: none; field-sizing: content; max-width: 100%; padding: 0 1px; border: 0; border-bottom: 2px solid var(--accent); border-radius: 0; background: none; color: var(--text); font: 500 var(--fs-3)/1.4 var(--font-ui); cursor: pointer; }
	.say option { background: var(--surface-1); color: var(--text); }
	.size { margin-top: 4px; color: var(--text-muted); font-size: var(--fs-2); }
	.size.tight { color: var(--wait-text); }
	.chk { position: relative; display: flex; align-items: center; gap: 10px; min-height: 40px; margin-top: 10px; font: 400 var(--fs-3)/1.35 var(--font-ui); cursor: pointer; }
	.chk input { position: absolute; opacity: 0; width: 22px; height: 22px; margin: 0; }
	.chk i { width: 22px; height: 22px; flex: none; display: grid; place-items: center; border-radius: var(--r-s); background: var(--surface-2); box-shadow: inset 0 0 0 1px var(--text-muted); color: transparent; }
	.chk input:checked + i { background: var(--accent); box-shadow: none; color: var(--surface-1); }
	.chk input:focus-visible + i, .seas button:focus-visible, .say select:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.does { display: flex; flex-wrap: wrap; gap: 7px; margin-top: auto; padding-top: 20px; }
	.does .hb-btn { min-height: 44px; padding-inline: 19px; }
	.art { position: relative; min-width: 0; background: var(--surface-2); }
	.art img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
	.art.tall img { object-position: 50% 25%; }
	.art::after { content: ''; position: absolute; inset: 0; background: linear-gradient(to right, var(--surface-1), color-mix(in srgb, var(--surface-1) 72%, transparent) 16%, color-mix(in srgb, var(--surface-1) 26%, transparent) 38%, transparent 62%); }
	.cls { position: absolute; top: 12px; inset-inline-end: 12px; z-index: 2; background: var(--surface-1); color: var(--text); }
	.cls:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	.over { width: 100%; max-width: none; max-height: 90dvh; margin: auto 0 0; padding: 0; border: 0; background: none; overflow-y: auto; }
	.over::backdrop { background: var(--scrim); }
	.over .open { grid-template-columns: minmax(0, 1fr); min-height: 0; border-end-start-radius: 0; border-end-end-radius: 0; }
	.over .art { order: -1; height: 190px; }
	.over .art::after { background: linear-gradient(to top, var(--surface-1), transparent 60%); }
	.over .txt { padding: 4px 18px calc(24px + env(safe-area-inset-bottom, 0px)); }
	.over .does { width: 100%; }
	.over .does .hb-btn { flex: 1; }
	.over .does .hb-btn.y { flex: 1 0 100%; }
	@media (prefers-reduced-motion: no-preference) {
		.open { animation: unfold var(--speed-slow) ease-out; }
		.over .open { animation-name: rise; }
	}
	@keyframes unfold { from { clip-path: inset(0 0 100% 0 round 18px); } to { clip-path: inset(0 round 18px); } }
	@keyframes rise { from { transform: translateY(40%); } }
</style>
