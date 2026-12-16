<!-- Harbor's Add box (redesign 3, part 3; Ben approved the picture 2026-11-30).
     Three plain questions: what to get (everything, new episodes only,
     season 1 only, or pick seasons), which quality rule, and which folder,
     with the usual answers filled in so most of the time you just press Add.
     People who look after the Library add straight away; everyone else asks,
     and their request waits in Needs you. Movies in a series get "Also get
     the other N" (Ben's Yes: add the whole collection). One box for movies,
     shows, anime, music and manga. On a phone it slides up from the bottom. -->
<script lang="ts" module>
	export interface AddPick {
		kind: 'movie' | 'show' | 'artist' | 'manga';
		name: string;
		year?: number;
		art?: string;
		tmdb?: string;
		mbid?: string;
		anime?: boolean;
		/** Manga only: the sites it was found on. */
		on?: unknown[];
	}
</script>

<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message, ApiError } from '#lib/core/api.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { refreshInbox } from '#lib/core/inbox.svelte.ts';
	import type { LibraryFolder, PickRulesView, TitleView } from '#lib/core/types.ts';
	import { savedDefaults, startChoices } from '#lib/mediafiles/index.ts';
	import { askBody, collectionLine, seasonsKept, showAddBody, WHAT_NAME, type What } from './discover.ts';

	let { pick = $bindable(null), ondone }: { pick: AddPick | null; ondone?: (p: AddPick, state: 'here' | 'asked') => void } = $props();

	type Details = {
		overview?: string;
		genres?: string[];
		seasons?: { number: number; episode_count: number; year?: number }[];
		next_episode?: { season: number; air_date?: string };
		status?: string;
		dates?: { theaters?: string; digital?: string; first_air?: string };
		collection?: { name: string; parts: { tmdb_id: string; name: string; in_library?: boolean; title_id?: number; ask?: { state: string } | null }[] };
	};

	let dialog = $state<HTMLDialogElement>();
	let details = $state<Details | null>(null);
	let folders = $state<LibraryFolder[]>([]);
	let rules = $state<PickRulesView[]>([]);
	let what = $state<What>('all');
	let picked = $state<number[]>([]);
	let folderId = $state(0);
	let rulesId = $state(0);
	let start = $state(true);
	let whole = $state(false);
	let busy = $state(false);
	let error = $state('');

	const manager = $derived(session.can('manage_library'));
	const kindWord = $derived(pick?.kind === 'artist' ? 'Music' : pick?.kind === 'manga' ? 'Manga' : pick?.anime ? 'Anime' : pick?.kind === 'show' ? 'Show' : 'Movie');
	const kindColor = $derived(pick?.kind === 'artist' ? 'var(--sea-music)' : pick?.kind === 'manga' ? 'var(--sea-manga)' : pick?.anime ? 'var(--sea-anime)' : pick?.kind === 'show' ? 'var(--sea-shows)' : 'var(--sea-movies)');
	const folderKind = $derived(pick?.kind === 'artist' ? 'artist' : pick?.kind === 'show' ? 'show' : 'movie');
	const myFolders = $derived(folders.filter((f) => f.kind === folderKind));
	const myRules = $derived(rules.filter((r) => !r.kinds.length || r.kinds.includes(folderKind)));
	const folder = $derived(myFolders.find((f) => f.id === folderId));
	const seasons = $derived((details?.seasons ?? []).filter((s) => s.number > 0));
	const coll = $derived(pick?.kind === 'movie' && pick.tmdb ? collectionLine(details?.collection, pick.tmdb) : null);
	const notOut = $derived.by(() => {
		const d = details?.dates?.digital || details?.dates?.theaters;
		return pick?.kind === 'movie' && d ? new Date(d) > new Date() : false;
	});
	const factLine = $derived.by(() => {
		if (!pick) return '';
		const bits: string[] = [];
		if (pick.year) bits.push(String(pick.year));
		if (pick.kind === 'show' && seasons.length) {
			let s = `${seasons.length} ${seasons.length === 1 ? 'season' : 'seasons'}`;
			const n = details?.next_episode;
			if (n?.air_date && n.season > seasons.length) s += `, season ${n.season} starts ${new Date(n.air_date).toLocaleDateString('en-US', { month: 'long', year: 'numeric' })}`;
			bits.push(s);
		}
		if (details?.genres?.length) bits.push(details.genres.slice(0, 2).join(', '));
		return bits.join(' · ');
	});
	const whatChoices = $derived<What[]>(pick?.kind === 'show' ? ['all', 'future', 'first', 'pick'] : pick?.kind === 'artist' ? ['all', 'future'] : []);
	const whatName = (w: What) => (pick?.kind === 'artist' ? (w === 'all' ? 'Every album' : 'New albums only') : WHAT_NAME[w]);

	$effect(() => {
		if (!dialog) return;
		if (pick && !dialog.open) {
			void openFor(pick);
			dialog.showModal();
		} else if (!pick && dialog.open) dialog.close();
	});

	let opens = 0;
	async function openFor(p: AddPick) {
		const mine = ++opens;
		details = null;
		what = 'all';
		picked = [];
		start = true;
		whole = false;
		error = '';
		if ((p.kind === 'movie' || p.kind === 'show') && p.tmdb) {
			api.get<Details>(`/metadata/${p.kind}/${p.tmdb}`).then((d) => mine === opens && (details = d), () => {});
		}
		if (!manager || p.kind === 'manga') return;
		try {
			const [f, r, d] = await Promise.all([
				folders.length ? Promise.resolve({ library_folders: folders }) : api.get<{ library_folders: LibraryFolder[] }>('/library-folders'),
				rules.length ? Promise.resolve({ pick_rules: rules }) : api.get<{ pick_rules: PickRulesView[] }>('/pick-rules'),
				savedDefaults.load()
			]);
			if (mine !== opens) return;
			folders = f.library_folders ?? [];
			rules = r.pick_rules ?? [];
			if (p.kind === 'artist') {
				const fs = folders.filter((x) => x.kind === 'artist');
				folderId = fs.find((x) => x.health === 'ok')?.id ?? fs[0]?.id ?? 0;
				const own = fs.find((x) => x.id === folderId)?.default_pick_rules_id;
				const rs = rules.filter((x) => !x.kinds.length || x.kinds.includes('artist'));
				rulesId = rs.find((x) => x.id === own)?.id ?? rs[0]?.id ?? 0;
			} else {
				const s = startChoices(d, folders, rules, p.kind);
				folderId = s.folderId;
				rulesId = s.rulesId;
			}
		} catch (e) {
			error = `Harbor could not read your folders: ${message(e)}`;
		}
	}

	function close() {
		pick = null;
	}

	function toggleSeason(n: number) {
		picked = picked.includes(n) ? picked.filter((x) => x !== n) : [...picked, n];
	}

	async function addMovie(tmdb: string): Promise<TitleView> {
		return (await api.post<{ title: TitleView }>('/titles', { id: `tmdb:${tmdb}`, follow: true, library_folder_id: folderId, pick_rules_id: rulesId, search_on_add: start })).title;
	}

	async function add() {
		if (!pick || busy) return;
		const p = pick;
		if (p.kind === 'show' && what === 'pick' && !picked.length) return void (error = 'Pick at least one season.');
		busy = true;
		error = '';
		try {
			let state: 'here' | 'asked' = 'here';
			if (p.kind === 'manga') {
				await api.post('/harbor/manga/get', { title: p.name, on: p.on ?? [] });
				toasts.push(`Getting ${p.name}`, 'ok', { body: 'Every chapter Harbor can find. Watch it on the Manga page.' });
			} else if (!manager) {
				const body = p.kind === 'artist' ? { kind: 'artist', id: `mbid:${p.mbid}`, albums: [], follow: true } : askBody({ kind: p.kind, tmdb: p.tmdb ?? '', what, picked });
				const r = await api.post<{ ask: { state: string }; joined: boolean }>('/asks', body);
				state = r.ask.state === 'asked' ? 'asked' : 'here';
				toasts.push(r.joined ? `${p.name} was already asked for` : r.ask.state === 'asked' ? `Asked for ${p.name}` : `Getting ${p.name}`, 'ok', { body: r.ask.state === 'asked' ? 'It waits for a yes on the Requests page.' : 'Harbor is on it.' });
			} else if (p.kind === 'movie') {
				await addMovie(p.tmdb ?? '');
				let extra = 0;
				if (whole && coll) {
					for (const id of coll.missing) {
						try {
							await addMovie(id);
							extra++;
						} catch {
							// One that cannot be added does not stop the rest.
						}
					}
				}
				toasts.push(`Added ${p.name}${extra ? ` and ${extra} more from ${coll?.name}` : ''}`, 'ok', { body: start ? 'Harbor is looking for a copy now.' : 'It is in your Library. Harbor looks later.' });
			} else if (p.kind === 'show') {
				const t = (await api.post<{ title: TitleView }>('/shows', showAddBody({ id: `tmdb:${p.tmdb}`, what, folderId, rulesId, start }))).title;
				const keep = seasonsKept(what, picked);
				for (const n of keep) await api.put(`/titles/${t.id}/seasons/${n}`, { keep_up_to_date: true });
				if (keep.length && start) await api.post(`/titles/${t.id}/search`, {}).catch(() => {});
				toasts.push(`Added ${p.name}`, 'ok', { body: start ? 'Harbor is looking for episodes now.' : 'It is in your Library. Harbor looks later.' });
			} else {
				await api.post('/artists', { id: `mbid:${p.mbid}`, follow: true, library_folder_id: folderId, pick_rules_id: rulesId, keep_up_to_date: true, albums: what === 'future' ? 'future' : 'all', new_albums: 'all' });
				toasts.push(`Added ${p.name}`, 'ok', { body: 'Harbor looks for the albums now.' });
			}
			void refreshInbox();
			ondone?.(p, state);
			close();
		} catch (e) {
			if (e instanceof ApiError && e.status === 409) {
				toasts.push(`${p.name} is already in your Library`, 'info');
				ondone?.(p, 'here');
				close();
			} else error = message(e);
		} finally {
			busy = false;
		}
	}
</script>

<dialog bind:this={dialog} class="hab" aria-label={pick ? `Add ${pick.name}` : 'Add'} onclose={() => (pick = null)} onclick={(e) => e.target === dialog && close()} data-testid="harbor-add-box">
	{#if pick}
		<div class="hab-panel">
			<div class="hab-top">
				<span class="hab-art">{#if pick.art}<img src={pick.kind === 'manga' ? pick.art : sized(pick.art, 'poster', 180)} alt="" />{:else}<span>{pick.name.slice(0, 1)}</span>{/if}</span>
				<div class="hab-words">
					<span class="hab-kind" style:--c={kindColor}><i></i>{kindWord}</span>
					<h2>{pick.name}</h2>
					{#if factLine}<p class="hab-facts">{factLine}</p>{/if}
					{#if details?.overview}<p class="hab-story">{details.overview}</p>{/if}
					{#if notOut}<p class="hab-soon">Not out yet. Ask now and it arrives by itself when it comes out.</p>{/if}
				</div>
				<button type="button" class="hab-x" onclick={close} aria-label="Close"><Icon name="x" size={20} /></button>
			</div>

			{#if whatChoices.length}
				<fieldset class="hab-q">
					<legend>What should Harbor get?</legend>
					<div class="hab-what">
						{#each whatChoices as w (w)}
							<label class:on={what === w}><input type="radio" name="hab-what" value={w} bind:group={what} />{whatName(w)}</label>
						{/each}
					</div>
					{#if what === 'pick' && seasons.length}
						<div class="hab-seasons" role="group" aria-label="Seasons">
							{#each seasons as s (s.number)}
								<button type="button" class:on={picked.includes(s.number)} aria-pressed={picked.includes(s.number)} onclick={() => toggleSeason(s.number)}>Season {s.number}<small>{s.episode_count} ep</small></button>
							{/each}
						</div>
					{/if}
				</fieldset>
			{/if}

			{#if manager && pick.kind !== 'manga'}
				<div class="hab-two">
					<label class="hab-q">
						<span class="hab-lbl">Quality rule</span>
						<span class="hab-sel"><Icon name="sliders" size={16} /><select bind:value={rulesId}>{#each myRules as r (r.id)}<option value={r.id}>{r.name}</option>{/each}</select><Icon name="chevronDown" size={16} /></span>
					</label>
					<label class="hab-q">
						<span class="hab-lbl">Goes into</span>
						<span class="hab-sel"><Icon name="folder" size={16} /><select bind:value={folderId}>{#each myFolders as f (f.id)}<option value={f.id}>{f.label || f.path}</option>{/each}</select><Icon name="chevronDown" size={16} /></span>
						{#if folder}<small class="hab-path">{folder.path}/{pick.name}{pick.year ? ` (${pick.year})` : ''}</small>{/if}
					</label>
				</div>
				{#if coll}
					<label class="hab-switch"><input type="checkbox" bind:checked={whole} /><span class="hab-knob" aria-hidden="true"></span><span><b>Also get the other {coll.missing.length} in {coll.name}</b><small>Adds every movie in the series you don't have yet</small></span></label>
				{/if}
				<label class="hab-switch"><input type="checkbox" bind:checked={start} /><span class="hab-knob" aria-hidden="true"></span><span><b>Start looking now</b><small>Off = add it to Library and look later</small></span></label>
			{:else if pick.kind === 'manga'}
				<p class="hab-note">Harbor gets every chapter it can find, from the sites in your manga rules, and keeps watching for new ones.</p>
			{:else}
				<p class="hab-note">Your request waits for a yes on the Requests page. You get a message in Glowfin when it arrives.</p>
			{/if}

			{#if error}<p class="hab-err" role="alert">{error}</p>{/if}

			<div class="hab-foot">
				<button type="button" class="hab-btn" onclick={close}>Cancel</button>
				<button type="button" class="hab-btn primary" disabled={busy} onclick={() => void add()} data-testid="harbor-add-go"><Icon name="plus" size={16} />{busy ? 'Adding…' : manager || pick.kind === 'manga' ? `Add ${pick.name}` : `Ask for ${pick.name}`}</button>
			</div>
		</div>
	{/if}
</dialog>

<style>
	.hab { padding: 0; border: 0; background: transparent; max-width: min(860px, calc(100vw - 32px)); width: 100%; color: var(--text); }
	.hab::backdrop { background: var(--scrim); }
	.hab-panel { display: grid; gap: 22px; padding: 26px 28px 0; border: 1px solid var(--line-strong); border-radius: var(--r-c); background: var(--surface-1); font-family: var(--font-ui); max-height: calc(100dvh - 48px); overflow: auto; }
	.hab-top { display: grid; grid-template-columns: 110px minmax(0, 1fr) auto; gap: 20px; align-items: start; }
	.hab-art { width: 110px; aspect-ratio: 2 / 3; border-radius: var(--r-b); overflow: hidden; background: var(--surface-3); display: grid; place-items: center; color: var(--text-faint); font: 600 var(--fs-5)/1 var(--font-ui); }
	.hab-art img { width: 100%; height: 100%; object-fit: cover; }
	.hab-words { display: grid; gap: 6px; min-width: 0; }
	.hab-kind { display: inline-flex; align-items: center; gap: 7px; color: var(--c); font: 500 var(--fs-2)/1 var(--font-ui); }
	.hab-kind i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); }
	.hab h2 { margin: 2px 0 0; font: 600 var(--fs-5)/1.2 var(--font-ui); }
	.hab-facts { margin: 0; color: var(--text-muted); font-size: var(--fs-3); }
	.hab-story { margin: 4px 0 0; color: var(--text); font-size: var(--fs-3); line-height: 1.45; display: -webkit-box; -webkit-line-clamp: 3; line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
	.hab-soon { margin: 2px 0 0; color: var(--wait-text); font-size: var(--fs-2); }
	.hab-x { width: 40px; height: 40px; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: transparent; color: var(--text-muted); cursor: pointer; }
	.hab-x:hover { background: var(--surface-2); color: var(--text); }
	.hab-q { display: grid; align-content: start; gap: 10px; margin: 0; padding: 0; border: 0; min-width: 0; }
	.hab-q legend, .hab-lbl { padding: 0; margin-bottom: 10px; font: 600 var(--fs-3)/1.2 var(--font-ui); }
	.hab-what { display: flex; flex-wrap: wrap; gap: 10px; }
	.hab-what label { display: inline-flex; align-items: center; gap: 10px; height: 46px; padding: 0 18px; border: 1px solid var(--line-strong); border-radius: var(--r-b); cursor: pointer; font: 500 var(--fs-3)/1 var(--font-ui); }
	.hab-what label.on { border-color: var(--accent); background: var(--accent-soft); }
	.hab-what input { accent-color: var(--accent); width: 18px; height: 18px; margin: 0; }
	.hab-seasons { display: flex; flex-wrap: wrap; gap: 8px; }
	.hab-seasons button { display: inline-flex; align-items: baseline; gap: 6px; height: 38px; padding: 0 14px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.hab-seasons button small { color: var(--text-faint); font-size: var(--fs-1); }
	.hab-seasons button.on { border-color: var(--accent); background: var(--accent-soft); }
	.hab-two { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }
	.hab-sel { position: relative; display: flex; align-items: center; gap: 10px; height: 48px; padding: 0 14px; border: 1px solid var(--line-strong); border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); }
	.hab-sel select { flex: 1; min-width: 0; appearance: none; border: 0; background: transparent; color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); cursor: pointer; outline: none; }
	.hab-sel select option { background: var(--surface-2); color: var(--text); }
	.hab-sel:focus-within { border-color: var(--accent); }
	.hab-path { color: var(--text-muted); font-size: var(--fs-2); overflow-wrap: anywhere; }
	.hab-switch { display: flex; align-items: center; gap: 14px; cursor: pointer; }
	.hab-switch input { position: absolute; opacity: 0; width: 1px; height: 1px; }
	.hab-knob { flex: none; position: relative; width: 50px; height: 28px; border-radius: var(--r-pill); background: var(--surface-3); transition: background var(--speed-out); }
	.hab-knob::after { content: ''; position: absolute; top: 3px; left: 3px; width: 22px; height: 22px; border-radius: 50%; background: #fff; transition: transform var(--speed-out); }
	.hab-switch input:checked + .hab-knob { background: var(--accent-fill); }
	.hab-switch input:checked + .hab-knob::after { transform: translateX(22px); }
	.hab-switch input:focus-visible + .hab-knob { box-shadow: var(--focus-ring); }
	.hab-switch b { display: block; font: 500 var(--fs-3)/1.3 var(--font-ui); }
	.hab-switch small { color: var(--text-muted); font-size: var(--fs-2); }
	.hab-note { margin: 0; color: var(--text-muted); font-size: var(--fs-3); line-height: 1.45; }
	.hab-err { margin: 0; color: var(--fail-text); font-size: var(--fs-2); }
	.hab-foot { position: sticky; bottom: 0; display: flex; justify-content: flex-end; gap: 12px; margin: 0 -28px; padding: 18px 28px; border-top: 1px solid var(--line); background: var(--surface-1); }
	.hab-btn { display: inline-flex; align-items: center; gap: 8px; height: 44px; padding: 0 20px; border-radius: var(--r-b); border: 0; background: transparent; color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); cursor: pointer; }
	.hab-btn:hover { background: var(--surface-2); }
	.hab-btn.primary { background: var(--accent-fill); color: var(--accent-ink); font-weight: 600; }
	.hab-btn.primary:hover:not(:disabled) { background: var(--accent-fill-hover); }
	.hab-btn:disabled { opacity: 0.6; cursor: default; }
	.hab-btn:focus-visible, .hab-x:focus-visible, .hab-seasons button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hab-what label:focus-within { box-shadow: var(--focus-ring); }
	@media (max-width: 767px) {
		.hab { margin: auto 0 0; max-width: 100vw; }
		.hab-panel { border-radius: 16px 16px 0 0; padding: 20px 16px 0; max-height: 90dvh; }
		.hab-top { grid-template-columns: 72px minmax(0, 1fr) auto; gap: 14px; }
		.hab-art { width: 72px; }
		.hab h2 { font-size: var(--fs-4); }
		.hab-two { grid-template-columns: 1fr; }
		.hab-what label { flex: 1 1 45%; justify-content: flex-start; }
		.hab-foot { margin: 0 -16px; padding: 14px 16px calc(14px + env(safe-area-inset-bottom)); }
		.hab-btn { flex: 1; justify-content: center; height: 50px; }
	}
</style>
