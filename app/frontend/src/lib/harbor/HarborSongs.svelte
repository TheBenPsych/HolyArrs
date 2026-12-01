<!-- Harbor: "Just this song" (Ben 2026-11-30). Find one song, hear a 30
     second preview first, then get only that song (the same take): normal
     sites first, Soulseek after. Glowfin's helper does the asking. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { clock, type Song } from './media.ts';

	let { open = $bindable(false), start = '' }: { open?: boolean; start?: string } = $props();

	let q = $state('');
	let found = $state<Song[] | null>(null);
	let failed = $state('');
	let looking = $state(false);
	let playing = $state<number | null>(null);
	let asked = $state<Record<number, string>>({});
	let audio: HTMLAudioElement | undefined = $state();

	$effect(() => {
		if (open && start && !q) {
			q = start;
			void find();
		}
		if (!open) stop();
	});

	async function find() {
		if (!q.trim()) return;
		looking = true;
		failed = '';
		try {
			found = (await api.get<{ songs: Song[] }>(`/harbor/media/songs?q=${encodeURIComponent(q.trim())}`)).songs;
		} catch (e) {
			failed = message(e);
		} finally {
			looking = false;
		}
	}
	function stop() {
		audio?.pause();
		playing = null;
	}
	async function preview(s: Song) {
		if (playing === s.id) return stop();
		stop();
		try {
			const p = await api.get<{ url: string }>(`/harbor/media/preview?id=${s.id}`);
			if (!audio) return;
			audio.src = p.url;
			playing = s.id;
			await audio.play();
		} catch (e) {
			playing = null;
			toasts.push(message(e), 'fail');
		}
	}
	async function getSong(s: Song) {
		asked[s.id] = 'Asking…';
		try {
			const r = await api.post<{ words?: string; state?: string }>('/harbor/media/song', { id: s.id });
			asked[s.id] = 'Asked for';
			toasts.push(`Getting "${s.title}" by ${s.artist}. ${r.words ?? 'It shows under Downloads soon.'}`, 'ok');
		} catch (e) {
			delete asked[s.id];
			toasts.push(message(e), 'fail');
		}
	}
</script>

<Sheet bind:open title="Just this song" description="Only the song you pick, the same take, not the whole album. Normal sites first, then Soulseek." placement="right" size="lg">
	<div class="hm-drawer" data-testid="harbor-songs">
		<form class="hm-tools" onsubmit={(e) => (e.preventDefault(), void find())}>
			<input class="hm-input hm-grow" bind:value={q} placeholder="Song name and artist" aria-label="Song name and artist" />
			<button type="submit" class="hm-btn primary" disabled={looking || !q.trim()}><Icon name="search" size={15} />Find</button>
		</form>
		{#if failed}<p class="hm-bad">{failed}</p>{/if}
		{#if looking}<p class="hm-note">Looking…</p>{/if}
		{#if found}
			<div class="hm-list">
				{#if !found.length}<p class="hm-empty">No songs match that.</p>{/if}
				{#each found as s (s.id)}
					<div class="hm-row">
						<button type="button" class="hm-btn sm ghost sg-play" aria-label={playing === s.id ? 'Stop the preview' : `Hear a preview of ${s.title}`} onclick={() => void preview(s)}><Icon name={playing === s.id ? 'pause' : 'play'} size={15} /></button>
						{#if s.cover}<img class="hm-thumb sq" src={s.cover} alt="" loading="lazy" />{/if}
						<span class="hm-t"><b>{s.title}{s.explicit ? ' (explicit)' : ''}</b><span>{s.artist} · {s.album} · {clock(s.seconds)}</span></span>
						<span class="hm-end">
							<button type="button" class="hm-btn sm" class:primary={!asked[s.id]} disabled={!!asked[s.id]} onclick={() => void getSong(s)}>{asked[s.id] ?? 'Get this song'}</button>
						</span>
					</div>
				{/each}
			</div>
			<p class="hm-note">Press play to hear 30 seconds before you get it.</p>
		{/if}
		<audio bind:this={audio} onended={() => (playing = null)} preload="none"></audio>
	</div>
</Sheet>

<style>
	.sg-play { width: 34px; padding: 0; justify-content: center; }
</style>
