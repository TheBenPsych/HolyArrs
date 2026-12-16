<!-- Harbor: "Get a playlist" (Ben 2026-11-30). Two steps: load the list first
     (a Spotify, YouTube, Deezer or Apple Music link, or a pasted list of
     songs), untick the songs you don't want, then get the rest. "Keep it in
     step" checks the playlist every day and gets songs added to it later. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { clock, toGet, type PlaylistDraft, type PlaylistRow } from './media.ts';

	let { open = $bindable(false) }: { open?: boolean } = $props();

	let link = $state('');
	let draft = $state<PlaylistDraft | null>(null);
	let ticked = $state(new Set<number>());
	let name = $state('');
	let keep = $state(true);
	let busy = $state(false);
	let failed = $state('');
	let mine = $state<PlaylistRow[]>([]);

	const getting = $derived(draft ? toGet(draft.songs, ticked) : 0);
	const canKeep = $derived(/^https?:\/\//i.test(link.trim()));

	async function loadMine() {
		try {
			mine = (await api.get<{ playlists: PlaylistRow[] }>('/harbor/media/playlists')).playlists;
		} catch {
			mine = [];
		}
	}
	onMount(() => void loadMine());
	$effect(() => {
		if (open) void loadMine();
	});

	async function load() {
		busy = true;
		failed = '';
		try {
			const d = await api.post<PlaylistDraft>('/harbor/media/playlist/load', { link: link.trim() });
			draft = d;
			name = d.name;
			ticked = new Set(d.songs.filter((s) => !s.here).map((s) => s.id));
		} catch (e) {
			failed = message(e);
		} finally {
			busy = false;
		}
	}
	function flip(id: number) {
		const n = new Set(ticked);
		if (n.has(id)) n.delete(id);
		else n.add(id);
		ticked = n;
	}
	function all(on: boolean) {
		ticked = on && draft ? new Set(draft.songs.filter((s) => !s.here).map((s) => s.id)) : new Set();
	}
	async function getThem() {
		if (!draft) return;
		busy = true;
		try {
			const r = await api.post<{ words: string }>('/harbor/media/playlist/get', { draft: draft.draft, ids: [...ticked], name, keep: keep && canKeep });
			toasts.push(r.words, 'ok');
			draft = null;
			link = '';
			await loadMine();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = false;
		}
	}
	async function keepOff(p: PlaylistRow) {
		try {
			mine = (await api.post<{ playlists: PlaylistRow[] }>(`/harbor/media/playlist/${p.id}/keep-off`, {})).playlists;
			toasts.push(`"${p.name}" won't be kept in step any more.`, 'ok');
		} catch (e) {
			toasts.push(message(e), 'fail');
		}
	}
</script>

<Sheet bind:open title="Get a playlist" description="Load it first, untick what you don't want, then get the rest." placement="right" size="lg">
	<div class="hm-drawer" data-testid="harbor-playlist">
		{#if !draft}
			<h3>Step 1 · Load the list</h3>
			<textarea class="hm-input" bind:value={link} placeholder={'Paste a Spotify, YouTube, Deezer or Apple Music playlist link.\nOr paste songs, one per line: Artist - Song'} aria-label="Playlist link or list of songs"></textarea>
			{#if failed}<p class="hm-bad">{failed}</p>{/if}
			<div class="hm-foot"><button type="button" class="hm-btn primary" disabled={busy || !link.trim()} onclick={() => void load()}>{busy ? 'Loading…' : 'Load the list'}</button></div>
		{:else}
			<h3>Step 2 · Untick what you don't want</h3>
			<input class="hm-input" bind:value={name} aria-label="Playlist name" />
			<p class="hm-note">{draft.songs.length} songs found{draft.here ? `, ${draft.here} already here` : ''}{draft.lost.length ? `, ${draft.lost.length} couldn't be matched` : ''}.
				<button type="button" class="hm-link" onclick={() => all(true)}>Tick all</button> · <button type="button" class="hm-link" onclick={() => all(false)}>Untick all</button></p>
			<div class="hm-list pl-list">
				{#each draft.songs as s (s.id)}
					<label class="hm-tick">
						<input type="checkbox" checked={s.here || ticked.has(s.id)} disabled={s.here} onchange={() => flip(s.id)} />
						{#if s.cover}<img class="pl-cov" src={s.cover} alt="" loading="lazy" />{/if}
						<span class="hm-t pl-t"><b>{s.title}</b><span>{s.artist} · {clock(s.seconds)}</span></span>
						{#if s.here}<span class="hm-st"><i></i>Here</span>{/if}
					</label>
				{/each}
			</div>
			{#if draft.lost.length}
				<details class="hm-note"><summary>{draft.lost.length} couldn't be matched</summary>{draft.lost.map((l) => `${l.artist} - ${l.title}`).join(' · ')}</details>
			{/if}
			<label class="hm-sw" class:pl-off={!canKeep}>
				<input type="checkbox" bind:checked={keep} disabled={!canKeep} />
				<span class="hm-t"><b>Keep it in step</b><span class="hm-note">{canKeep ? 'Checks the playlist every day and gets songs added to it later. Songs you unticked stay skipped.' : 'Only for playlist links, not pasted lists.'}</span></span>
			</label>
			<div class="hm-foot">
				<button type="button" class="hm-btn ghost" onclick={() => (draft = null)}>Back</button>
				<button type="button" class="hm-btn primary" disabled={busy || (!getting && !draft.here)} onclick={() => void getThem()}>Get {getting} {getting === 1 ? 'song' : 'songs'}</button>
			</div>
		{/if}

		{#if mine.length}
			<h3>Your playlists</h3>
			<div class="hm-list">
				{#each mine.slice(0, 12) as p (p.id)}
					<div class="hm-row">
						<span class="hm-t"><b>{p.name}</b><span>{p.words}</span><span class="hm-pbar"><i style:width="{Math.round(p.bar * 100)}%"></i></span></span>
						<span class="hm-end">{#if p.keep}<button type="button" class="hm-btn sm ghost" onclick={() => void keepOff(p)} title="Stop keeping it in step"><Icon name="refresh" size={14} />In step</button>{/if}</span>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</Sheet>

<style>
	.pl-list { max-height: 46vh; overflow: auto; }
	.pl-cov { width: 32px; height: 32px; border-radius: var(--r-s); object-fit: cover; flex: none; }
	.pl-t { flex: 1; min-width: 0; display: flex; flex-direction: column; }
	.pl-t b { font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.pl-t span { color: var(--text-muted); font-size: var(--fs-2); }
	.pl-off { opacity: 0.6; }
	.hm-sw .hm-t { display: flex; flex-direction: column; gap: 2px; }
</style>
