<!-- An artist's albums as covers (redesign 4, batch 5): grey when missing, part
     coloured when some songs are missing, and one line under each that only
     speaks up when there is something to say. -->
<script lang="ts">
	import type { AlbumSummary } from '#lib/core/types.ts';
	import HarborWall from './HarborWall.svelte';
	import { albumTide, albumWords } from './music.ts';

	let { albums, href, cover }: { albums: AlbumSummary[]; href: (a: AlbumSummary) => string; cover: (id: number) => string } = $props();
</script>

<HarborWall square testid="album-covers" itemid="album-cover" items={albums.map((a) => ({ key: a.id, href: href(a), name: a.name, src: cover(a.id), tide: albumTide(a), ...albumWords(a), out: !a.included }))} />
