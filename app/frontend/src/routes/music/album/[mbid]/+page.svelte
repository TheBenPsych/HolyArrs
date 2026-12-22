<script lang="ts">
	import { t, appLocale } from '#lib/core/i18n/i18n.svelte.ts';
	import { dragScroll } from '#lib/ui/drag-scroll.ts';
	import { copyText } from '#lib/ui/clipboard.ts';
	import '#lib/harbor/harbor-title.css'; // Harbor
	import '#lib/harbor/harbor-music.css'; // Harbor
	import { HarborTop } from '#lib/harbor/index.ts'; // Harbor
	import PageLoader from '#lib/ui/PageLoader.svelte';
	import LoadError from '#lib/ui/LoadError.svelte';
	import Shelf from '#lib/ui/Shelf.svelte';
	import PosterCard from '#lib/ui/PosterCard.svelte';
	import PersonCircle from '#lib/ui/PersonCircle.svelte';
	import Chip from '#lib/ui/Chip.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { SkRail, SkTrackRow } from '#lib/ui/sk/index.ts';
	import ArtPlaceholder from '#lib/ui/ArtPlaceholder.svelte';
	import ActionButton from '#lib/ui/ActionButton.svelte';
	import { followHint, followLabel, followPath, setFollow } from '#lib/ui/follow.ts';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import { AskArtistDialog, AddArtistDialog } from '#lib/requests/index.ts';
	import { albumYear, GapNotice, gapWaits, keepShown, noSongsLine, reaskWhileIncomplete, sameLists, sameTracks, TRACK_REASK_MS, trackListView, albumArtistFix, albumHref, appPicture, artistHref, musicLoadError, askAgainOnce, coreIfSlow, coverFor, withCover, kindWord, length, owned, type AlbumCoreData, type AlbumPageData, type PageAlbum, type PageArtist, type PageCredit, type PageTrack } from '#lib/music/index.ts';
	import type { LookupArtist, MusicSettings } from '#lib/music/index.ts';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, message } from '#lib/core/api.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { refreshInbox } from '#lib/core/inbox.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { to } from '#lib/core/paths.ts';
	import type { Ask, LibraryFolder, PickRulesView } from '#lib/core/types.ts';

	// An album's page: the cover beside its title and actions, the tracklist with what the Library has, its other editions, and where to go next.
	const mbid = $derived((page.params.mbid ?? '').toLowerCase());
	const artist = $derived((page.url.searchParams.get('artist') ?? '').toLowerCase());
	// Hero first: the core answer draws the cover, name and artist; the full answer (tracks, editions, more by) and the similar artists follow.
	let core = $state<AlbumCoreData | null>(null);
	let data = $state<AlbumPageData | null>(null);
	let similar = $state<PageArtist[] | null>(null);
	let error = $state('');
	let errorNet = $state(false);
	let busy = $state(false);
	let lookup = $state<LookupArtist | null>(null);
	let folders = $state<LibraryFolder[]>([]);
	let rules = $state<PickRulesView[]>([]);
	let defaults = $state<MusicSettings | null>(null);
	let askDialog: ReturnType<typeof AskArtistDialog> | undefined = $state();
	let addDialog: ReturnType<typeof AddArtistDialog> | undefined = $state();
	let askedHere = $state(false);
	let near = $state<PageCredit[] | null>(null);
	const moreBy = $derived(withCover(data?.more_by));
	let edition = $state('');
	let asking = $state(false);
	// A slow source: the answer came incomplete and is asked again quietly (lib/music/reask.ts).
	let reasking = $state(false);
	// The answer was already kept by the app (fetched ahead or seen within a minute), so no loader hold.
	let fromCache = $state(false);
	let leave: AbortController | null = null;

	const manage = $derived(session.can('manage_library'));
	const mayAsk = $derived(session.can('ask'));

	function load() {
		const want = `${mbid}|${artist}`;
		const still = () => want === `${mbid}|${artist}`;
		busy = true;
		error = '';
		leave?.abort();
		const stop = (leave = new AbortController());
		const full = `/music/albums/${mbid}?artist=${artist}&similar=0`;
		fromCache = api.has(full) || (!!artist && api.has(`/music/albums/${mbid}?part=core&artist=${artist}`));
		// All at once: the hero, the tracks, the similar artists and the ask state.
		const fullRead = askAgainOnce(() => api.get<AlbumPageData>(full));
		void fullRead.then((d) => {
			if (!still()) return;
			// An incomplete answer is shown, then asked again quietly and merged in, keeping what is on screen.
			void reaskWhileIncomplete(d, () => api.get<AlbumPageData>(full), (v, pending) => {
				if (!still() || stop.signal.aborted) return;
				data = keepShown(data, v, ['tracks', 'editions', 'more_by']);
				reasking = pending;
			}, stop.signal, gapWaits(d, TRACK_REASK_MS), undefined, (a, b) => (a.tracks.length ? sameLists<AlbumPageData>(['tracks', 'editions', 'more_by'])(a, b) : sameTracks(a, b)));
			// A link with a missing or wrong artist is mended quietly: the address takes the album's real artist.
			const fix = albumArtistFix(artist, d.artist?.mbid);
			if (fix && artist && typeof history !== 'undefined') {
				const u = new URL(location.href);
				u.searchParams.set('artist', fix);
				try { history.replaceState(history.state, '', u); } catch { /* the address stays as it was */ }
			}
			// A bare album link learns its artist from the full answer: ask the nearby albums now.
			const found = d.artist?.mbid;
			if (!artist && found) void api.get<{ near: PageCredit[] }>(`/music/albums/${mbid}?part=near&artist=${found}`).then((r) => still() && (near = withCover(r.near))).catch(() => still() && (near = []));
		}).catch((e) => {
			if (!still()) return;
			({ text: error, network: errorNet } = musicLoadError(e, 'album'));
		}).finally(() => {
			if (still()) busy = false;
		});
		// The quick core and nearby parts need the artist; a bare album link waits for the full answer instead. The full answer holds the core, so the quick core is asked only when the full one is slow.
		if (artist) void coreIfSlow(fullRead, () => api.get<AlbumCoreData>(`/music/albums/${mbid}?part=core&artist=${artist}`)).then((c) => c && still() && !data && (core = c)).catch(() => {});
		// A bare album link has no artist: skip the artist calls instead of asking for /music/artists/.
		if (!artist) similar = [];
		else void api.get<{ similar: PageArtist[] }>(`/music/artists/${artist}?part=similar&n=14`).then((r) => still() && (similar = withCover(r.similar))).catch(() => still() && (similar = []));
		if (artist) void api.get<{ near: PageCredit[] }>(`/music/albums/${mbid}?part=near&artist=${artist}`).then((r) => still() && (near = withCover(r.near))).catch(() => still() && (near = []));
		if (artist) void api.get<{ artists: LookupArtist[] }>(`/artists/lookup?term=${encodeURIComponent(`mbid:${artist}`)}`).then((r) => {
			if (still()) lookup = r.artists[0] ?? null;
		}).catch(() => {});
	}

	$effect(() => {
		void mbid;
		void artist;
		core = null;
		data = null;
		similar = null;
		near = null;
		edition = '';
		lookup = null;
		askedHere = false;
		reasking = false;
		showEditions = false;
		void load();
		return () => leave?.abort();
	});

	onMount(() => {
		if (session.can('manage_library')) {
			void api.get<{ library_folders: LibraryFolder[] }>('/library-folders').then((r) => (folders = r.library_folders)).catch(() => {});
			void api.get<{ pick_rules: PickRulesView[] }>('/pick-rules').then((r) => (rules = r.pick_rules)).catch(() => {});
			void api.get<MusicSettings>('/settings/music').then((r) => (defaults = r)).catch(() => {});
		}
	});

	const hero = $derived<AlbumCoreData | null>(data ?? core);
	// A cover the server has not stored yet is asked for again while the page is open (20 s, 70 s, 150 s) and swaps in once stored; until then the placeholder shows.
	const COVER_RETRY = [20000, 70000, 150000];
	let coverTry = $state(0);
	let coverFailed = $state(false);
	const cover = $derived.by(() => {
		const p = appPicture(hero?.image);
		return p && coverTry ? `${p}${p.includes('?') ? '&' : '?'}fresh=${coverTry}` : p;
	});
	// The hero cover at its slot (the big size only on sharp screens), on its main colour until it arrives; the preload asks the same address.
	const heroCover = $derived(coverFor(cover, 260, undefined, true).src);
	const songs = $derived.by(() => {
		const n = list.length;
		const ms = picked?.list?.length ? list.reduce((s, t) => s + (t.length_ms ?? 0), 0) : (data?.length_ms ?? 0);
		const min = Math.round(ms / 60000);
		return [n ? (n === 1 ? t('music.song', { n }) : t('music.songs', { n })) : '', min ? (min === 1 ? t('music.minute', { n: min }) : t('music.minutes', { n: min })) : ''].filter(Boolean).join(', ');
	});
	const released = $derived.by(() => {
		const d = data?.release_date;
		if (!d || !/^\d{4}-\d{2}-\d{2}$/.test(d)) return d ?? '';
		return new Date(`${d}T12:00:00`).toLocaleDateString(appLocale(), { day: 'numeric', month: 'long', year: 'numeric' });
	});
	let showEditions = $state(false);
	// Follow the artist (in the Library): a round bell beside the main action, so both sides match.
	let following = $state(false);
	let followBusy = $state(false);
	$effect(() => {
		const id = titleId;
		following = false;
		if (id) api.get<{ following: boolean }>(followPath({ titleId: id })).then((r) => (following = r.following), () => {});
	});
	async function flipFollow() {
		if (!titleId || followBusy) return;
		followBusy = true;
		try {
			following = await setFollow(api, { titleId }, !following);
		} catch (e) {
			toasts.push(t('music.couldnTUpdateFollow'), 'fail', { body: message(e) });
		} finally {
			followBusy = false;
		}
	}
	function copy(text: string, done: string, failed: string) {
		void copyText(text).then((ok) => (ok ? toasts.push(done, 'ok') : toasts.push(failed, 'fail', { body: t('music.selectItInstead') })));
	}
	const albumLink = $derived(typeof location === 'undefined' ? '' : location.href);
	function trackItems(tr: PageTrack): MenuItem[] {
		const items: MenuItem[] = [
			{ label: t('music.copySongName'), icon: 'copy', onselect: () => copy(`${tr.name} · ${hero?.artist.name ?? ''}`, t('music.songNameCopied'), t('music.couldnTCopySong')) },
			{ label: t('music.copyAlbumLink'), icon: 'copy', onselect: () => copy(albumLink, t('music.albumLinkCopied'), t('music.couldnTCopyAlbum')) }
		];
		if (titleId) items.push({ label: t('music.openInLibrary'), icon: 'library', onselect: () => void goto(to(data?.part_id ? `/library/${titleId}/albums/${data.part_id}` : `/library/${titleId}`)) });
		return items;
	}
	$effect(() => {
		void hero?.mbid;
		coverTry = 0;
	});
	$effect(() => {
		void cover;
		coverFailed = false;
	});
	$effect(() => {
		if (!coverFailed || coverTry >= COVER_RETRY.length) return;
		const t = setTimeout(() => (coverTry += 1), COVER_RETRY[coverTry]);
		return () => clearTimeout(t);
	});
	const titleId = $derived(data?.title_id || lookup?.title_id || 0);
	const asked = $derived(askedHere || !!lookup?.ask?.albums?.some((a) => a.mbid === mbid) || (!!lookup?.ask && !lookup.ask.albums?.length));
	// The editions switcher: the picked edition's own list, else the main one.
	const picked = $derived(data?.editions.find((e) => e.mbid === edition) ?? null);
	const list = $derived<PageTrack[]>(picked?.list?.length ? picked.list : (data?.tracks ?? []));
	const discs = $derived.by(() => {
		const m = new Map<number, PageTrack[]>();
		for (const t of list) m.set(t.disc, [...(m.get(t.disc) ?? []), t]);
		return [...m.entries()];
	});
	const haveCount = $derived(list.filter((t) => t.have === 'in_library').length);
	const missingCount = $derived(list.filter((t) => t.have === 'missing').length);
	const meta = $derived.by(() => {
		if (!data) return [];
		const n = data.tracks.length;
		return [kindWord(data), albumYear(data.release_date), data.label, n ? (n === 1 ? t('music.track', { n }) : t('music.tracks', { n })) : '', length(data.length_ms, true)].filter(Boolean) as string[];
	});

	function act() {
		if (titleId) return void goto(to(data?.part_id ? `/library/${titleId}/albums/${data.part_id}` : `/library/${titleId}`));
		if (!lookup) return void toasts.push(t('music.stillReadingArtist'), 'fail', { body: t('music.tryAgainInA') });
		if (manage) addDialog?.open(lookup);
		else if (edition) void askEdition();
		else askDialog?.open(lookup, mbid);
	}

	/** A member who picked an edition asks for this album in that edition. */
	async function askEdition() {
		if (asking || !lookup) return;
		asking = true;
		try {
			const r = await api.post<{ ask: Ask; joined: boolean }>('/asks', { kind: 'artist', id: `mbid:${artist}`, albums: [mbid], editions: { [mbid]: edition } });
			onAsked(lookup, r);
		} catch (e) {
			toasts.push(t('music.couldnTSendRequest'), 'fail', { body: message(e) });
		} finally {
			asking = false;
		}
	}

	function onAsked(_a: LookupArtist, r: { ask: { name: string }; joined: boolean }) {
		askedHere = true;
		toasts.push(r.joined ? t('music.alreadyRequested', { what: hero?.name ?? '' }) : t('music.requested2', { what: hero?.name ?? '' }), 'ok', { body: r.joined ? t('music.youReOnThe') : t('music.waitingForApproval') });
		void refreshInbox();
	}

	const cta = $derived(titleId ? (data?.state && data.state !== 'not_included' ? t('music.openInLibrary') : t('music.manageInLibrary')) : asked ? t('music.asked') : manage ? t('music.addArtist') : t('music.askForThisAlbum'));

</script>

<svelte:head><title>{hero?.name ?? t('music.album')} · HolyArrs</title>{#if heroCover}<link rel="preload" as="image" href={heroCover} />{/if}</svelte:head>

{#snippet albumCard(a: PageAlbum)}
	{@const c = coverFor(appPicture(a.image), 200)}
	<PosterCard title={a.name} href={albumHref(a.mbid, data?.artist?.mbid || artist)} image={c.src} kind="artist" shape="square" music needsArt
		subtitle={[albumYear(a.release_date), kindWord(a)].filter(Boolean).join(' · ')} badges={a.explicit ? ['E'] : undefined} owned={owned(a)} />
{/snippet}

<div class="album tp harbor-artist harbor-songs">
	{#if error && !data}<LoadError hasData={false} message={error} network={errorNet} onretry={load} {busy} />{/if}
	<PageLoader loading={!hero && !error} cached={fromCache} label={t('music.loadingThisAlbum')} onretry={load}>
		{#if hero && !(error && !data)}
			<!-- Harbor: the same top as every page about one thing (lib/harbor/HarborTop). -->
			{#snippet under()}<p class="by-artist"><a href={artistHref(hero!.artist.mbid)}>{hero!.artist.name}</a></p>{/snippet}
			{#snippet does()}
				{#if !titleId && asked}<span class="got"><Icon name="check" size={17} />Asked for</span>
				{:else if titleId || manage || mayAsk}<button type="button" class="hb-btn y" disabled={!titleId && (!lookup || asking)} onclick={act} data-testid="album-ask"><Icon name={titleId ? 'library' : 'plus'} size={17} />{titleId ? cta : manage ? 'Get it' : 'Ask for it'}</button>{/if}
				{#if titleId}<ActionButton icon="bell" label={followLabel(following)} title={followHint('artist', following, false)} pressed={following} busy={followBusy} onclick={flipFollow} data-testid="follow" />{/if}
			{/snippet}
			<HarborTop
				testid="harbor-album-top" name={hero.name} row={titleId ? 'music' : 'discover'} square cover={heroCover || undefined} {under}
				crumbs={[titleId ? { href: to('/library?kind=artist'), label: 'Music' } : { href: to('/discover?kind=music'), label: 'Discover' }, { href: artistHref(hero.artist.mbid), label: hero.artist.name }]}
				line={[kindWord(hero).toLowerCase().replaceAll(' · ', ', '), albumYear(hero.release_date), data?.tracks.length ? `${data.tracks.length} ${data.tracks.length === 1 ? 'song' : 'songs'}` : ''].filter(Boolean).join(', ')}
				tagline={hero.disambiguation} actions={does} onbroken={() => (coverFailed = true)}
				sentence={data?.part_id && data.tracks.length ? (haveCount >= data.tracks.length ? 'All of it is on Glowfin.' : `${haveCount} of ${data.tracks.length} songs are on Glowfin.`) : asked && !titleId ? 'You asked for it. It waits for a yes on Requests.' : 'Not in your library yet.'}
			/>

			{#if !data}
				<section class="block" aria-busy="true" aria-label={t('music.loadingTheTracks')}>
					<div class="tracks">{#each Array.from({ length: 10 }, (_, i) => i) as i (i)}<SkTrackRow height={48} />{/each}</div>
				</section>
			{:else}
				<section class="block" aria-label={t('music.tracks2')}>
					{#if !data.tracks.length && data.gap}<GapNotice gap={data.gap} />
					{:else if trackListView(data.tracks.length, reasking) === 'skeleton'}<div class="tracks" aria-busy="true" aria-label={t('music.loadingTheTracks')}>{#each Array.from({ length: 10 }, (_, i) => i) as i (i)}<SkTrackRow height={48} />{/each}</div>
					{:else if trackListView(data.tracks.length, reasking) === 'gave-up'}<p class="note">{noSongsLine()}</p>{/if}
					{#each discs as [disc, tracks] (disc)}
						{#if discs.length > 1}<h3 class="disc">{t('music.disc', { n: disc })}</h3>{/if}
						<ol class="tracks">
							{#each tracks as tr (tr.disc * 1000 + tr.number)}
								<li class:have={tr.have === 'in_library'}>
									<span class="n">{tr.number}</span>
									<span class="t-name"><span class="t-title">{tr.name}</span>{#if tr.explicit}<span class="e" aria-label={t('music.explicit')}>E</span>{/if}</span>
									{#if tr.have}
										<span class="t-have {tr.have}" title={tr.have === 'in_library' ? t('music.inYourLibrary') : tr.have === 'downloading' ? t('music.downloading') : t('music.missing')}>
											<Icon name={tr.have === 'in_library' ? 'check' : tr.have === 'downloading' ? 'download' : 'dash'} size={14} />
											<span class="sr-only">{tr.have === 'in_library' ? t('music.inYourLibrary') : tr.have === 'downloading' ? t('music.downloading') : t('music.missing')}</span>
										</span>
									{:else}<span></span>{/if}
									<span class="t-len">{length(tr.length_ms)}</span>
									<span class="t-more"><Menu label={t('music.moreFor2', { name: tr.name })} items={trackItems(tr)} width={220} /></span>
								</li>
							{/each}
						</ol>
					{/each}
				</section>

				<footer class="foot" data-testid="album-foot">
					{#if released}<p>{released}</p>{/if}
					{#if songs}<p>{songs}</p>{/if}
					{#if data.label}<p>℗ {albumYear(data.release_date) ? `${albumYear(data.release_date)} ` : ''}{data.label}</p>{/if}
					{#if data.editions.length > 1}
						<button type="button" class="ed-link" aria-expanded={showEditions} onclick={() => (showEditions = !showEditions)} data-testid="album-editions-link">{t('music.editions', { n: data.editions.length })}{edition ? ` · ${picked?.label ?? ''}` : ''}</button>
						{#if showEditions}
							<div class="chips" role="toolbar" aria-label={t('music.editions2')} data-testid="album-editions">
								<Chip label={t('music.usual')} selected={!edition} onclick={() => (edition = '')} />
								{#each data.editions as ed (ed.mbid)}<Chip label={`${ed.label} · ${ed.tracks}`} selected={edition === ed.mbid} onclick={() => (edition = ed.mbid)} />{/each}
							</div>
							{#if edition && !titleId && mayAsk && !manage}<p>{t('music.askingNowAsksFor')}</p>{/if}
						{/if}
					{/if}
				</footer>
			{/if}

			<div class="band">
				{#if !data}
					<div class="sq-rail"><SkRail item="var(--music-item)" titleWidth="200px" /></div>
				{:else if moreBy.length}
					<Shelf title={t('music.moreBy', { name: data.artist.name })} href={artistHref(data.artist.mbid)} item="var(--music-item)" items={moreBy} key={(a) => a.mbid} placeholder="square" lines={1}>
						{#snippet card(a: PageAlbum)}{@render albumCard(a)}{/snippet}
					</Shelf>
				{/if}

				{#if near?.length}
					<Shelf title={t('music.fansAlsoLike')} item="var(--music-item)" items={near} key={(a) => a.mbid} placeholder="square" lines={2}>
						{#snippet card(a: PageCredit)}
							{@const c = coverFor(appPicture(a.image), 200)}
							<PosterCard title={a.name} href={albumHref(a.mbid, a.artist_mbid)} image={c.src} kind="artist" shape="square" music needsArt subtitle={a.artist_name} badges={a.explicit ? ['E'] : undefined} />
						{/snippet}
					</Shelf>
				{/if}

				{#if similar === null}
					<SkRail kind="person" item="168px" titleWidth="200px" />
				{:else if similar.length}
					<section class="block">
						<h2>{t('music.ifYouLike', { name: hero.artist.name })}</h2>
						<ul class="circles" use:dragScroll>{#each similar as p (p.mbid)}<li><PersonCircle name={p.name} image={appPicture(p.image)} href={artistHref(p.mbid)} size={152} needsArt /></li>{/each}</ul>
					</section>
				{/if}
			</div>
		{/if}
	</PageLoader>
</div>

{#if manage}
	<AddArtistDialog bind:this={addDialog} {folders} {rules} {defaults} onadded={(_a, added) => { toasts.push(t('music.added', { what: added.name }), 'ok', { body: t('music.fillingInAlbumsAnd') }); void load(); }} />
{:else if mayAsk}
	<AskArtistDialog bind:this={askDialog} onasked={onAsked} />
{/if}

<style>
	/* Harbor: the theme's own colours, not the cover's (harbor-music.css has the rest). */
	.album { display: flex; flex-direction: column; gap: 24px; min-width: 0; }
	.by-artist { margin: 6px 0 0; font: 400 var(--fs-3)/1.4 var(--font-ui); }
	.by-artist a { color: var(--accent-text); text-decoration: none; }
	.by-artist a:hover { text-decoration: underline; text-underline-offset: 3px; }
	.e { display: inline-grid; place-items: center; flex: none; width: 15px; height: 15px; margin-left: 8px; border-radius: var(--r-s); background: var(--text-muted); color: var(--bg); font: 700 10px/1 var(--font-ui); vertical-align: 2px; }
	.block { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
	h2 { margin: 0; }
	.disc { margin: 12px 0 0; color: var(--text-muted); font: 500 var(--fs-3)/1.3 var(--font-ui); }
	.note { margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.tracks { margin: 0; list-style: none; }
	.tracks li { display: grid; grid-template-columns: 28px minmax(0, 1fr) 20px 52px 36px; align-items: center; gap: 12px; min-height: 48px; }
	.tracks li + li { border-top: 1px solid var(--line); }
	.n { color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); font-variant-numeric: tabular-nums; }
	.t-name { display: flex; align-items: center; min-width: 0; font: 400 var(--fs-3)/1.3 var(--font-ui); }
	.t-title { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.t-have { display: grid; place-items: center; color: var(--text-muted); }
	.t-have.in_library { color: var(--accent); }
	.t-len { color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); font-variant-numeric: tabular-nums; text-align: right; }
	.t-more { display: grid; place-items: center; color: var(--text-muted); }
	.foot { display: flex; flex-direction: column; gap: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.foot p { margin: 0; }
	.ed-link { align-self: flex-start; margin-top: 8px; padding: 0; border: 0; background: none; color: var(--accent-text); font: inherit; text-decoration: underline; text-underline-offset: 3px; cursor: pointer; }
	.chips { display: flex; gap: 8px; flex-wrap: wrap; margin-top: 8px; }
	.band { display: flex; flex-direction: column; gap: 28px; min-width: 0; padding-bottom: 32px; }
	.circles { display: flex; gap: 18px; overflow-x: auto; margin: 0; padding: 4px 2px 8px; list-style: none; scrollbar-width: none; }
	.sq-rail { --poster-ratio: 1; }
	@media (max-width: 767px) {
		.album { gap: 20px; }
		.tracks li { grid-template-columns: 24px minmax(0, 1fr) 16px 44px 32px; gap: 10px; }
	}
</style>
