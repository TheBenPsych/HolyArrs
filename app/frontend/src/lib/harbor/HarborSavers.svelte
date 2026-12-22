<!-- Harbor Tidy: the space savers list and the doubles finder (redesign 3,
     picked later). Space savers are copies bigger than the shrinker's size
     goal that it hasn't made smaller yet: "Shrink first" moves them to
     the front of its line, and copies it can't shrink much (already x265 or
     AV1) offer Choose a smaller copy on the title page instead. Doubles are
     two files for one movie or episode, or one title added twice; Harbor
     never removes them by itself. Only reads, apart from Shrink first. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';

	type Saver = { title_id: number; name: string; kind: string; files: number; size: number; could_save: number; can_shrink: boolean; asked: boolean };
	type Double = { title_id: number; name: string; kind: 'copies' | 'titles'; what: string; other_id?: number; files: { name: string; size: number }[]; spare: number };

	let savers = $state<Saver[]>([]);
	let shrinker = $state(false);
	let doubles = $state<Double[]>([]);
	let allSavers = $state(false);
	let busy = $state<Record<number, boolean>>({});

	const gb = (b: number) => (b >= 1 << 30 ? `${(b / (1 << 30)).toFixed(1)} GB` : `${Math.max(1, Math.round(b / (1 << 20)))} MB`);
	const savable = $derived(savers.reduce((n, s) => n + Math.max(0, s.could_save), 0));
	const spare = $derived(doubles.reduce((n, d) => n + d.spare, 0));

	onMount(() => {
		api.get<{ titles: Saver[]; shrinker: boolean }>('/harbor/space-savers').then((r) => ((savers = r.titles ?? []), (shrinker = r.shrinker)), () => {});
		api.get<{ doubles: Double[] }>('/harbor/doubles').then((r) => (doubles = r.doubles ?? []), () => {});
	});

	async function first(s: Saver) {
		busy[s.title_id] = true;
		try {
			const r = await api.post<{ files: number }>('/harbor/space-savers/front', { title_id: s.title_id });
			s.asked = true;
			toasts.push(`${s.name}: ${r.files === 1 ? 'its file goes' : `${r.files} files go`} to the front of the shrink line.`, 'info');
		} catch (e) {
			toasts.push(e instanceof Error ? e.message : 'Harbor could not ask the shrinker.', 'fail');
		} finally {
			busy[s.title_id] = false;
		}
	}
</script>

{#if savers.length}
	<section class="sv" id="space-savers" data-testid="harbor-space-savers">
		<h2 class="hb-sect">Space savers<small>about {gb(savable)} to win back</small></h2>
		<p class="why">Copies bigger than the shrinker's size goal that it has not made smaller yet, biggest win first. Ones already in a small format can't shrink much, so get a smaller copy instead.</p>
		<div class="hb-deck">
			{#each allSavers ? savers : savers.slice(0, 12) as s (s.title_id)}
				<div class="hb-row">
					<a class="g" href={to(`/library/${s.title_id}`)}><b>{s.name}</b><small>{s.files > 1 ? `${s.files} files, ` : ''}{gb(s.size)}, about {gb(Math.max(0, s.could_save))} to save</small></a>
					{#if !s.can_shrink}
						<a class="hb-btn" href={to(`/library/${s.title_id}`)}>Choose a smaller copy</a>
					{:else if s.asked}
						<span class="ok">First in line</span>
					{:else}
						<button class="hb-btn" type="button" disabled={busy[s.title_id] || !shrinker} title={shrinker ? undefined : "Harbor can't reach the shrinker yet"} onclick={() => first(s)}>{busy[s.title_id] ? 'Asking…' : 'Shrink first'}</button>
					{/if}
				</div>
			{/each}
		</div>
		{#if savers.length > 12 && !allSavers}<button class="hb-btn q more" type="button" onclick={() => (allSavers = true)}>Show all {savers.length}</button>{/if}
	</section>
{/if}

{#if doubles.length}
	<section class="sv" id="doubles" data-testid="harbor-doubles">
		<h2 class="hb-sect">Doubles<small>{doubles.length}{spare ? `, ${gb(spare)} spare` : ''}</small></h2>
		<p class="why">The same movie or episode held twice. Open the title, keep the copy you want and remove the other. Harbor never removes these by itself.</p>
		<div class="hb-deck">
			{#each doubles as d (`${d.kind}:${d.title_id}:${d.what}`)}
				<div class="hb-row">
					<a class="g" href={to(`/library/${d.title_id}`)}><b>{d.name}{#if d.what && d.kind === 'copies' && d.what !== 'the movie'}<span>{` ${d.what}`}</span>{/if}</b>{#if d.kind === 'titles'}<small>Added twice</small>{:else}<small title={d.files.map((f) => f.name).join('\n')}>{d.files.length} copies, {d.files.map((f) => gb(f.size)).join(' and ')}</small>{/if}</a>
					{#if d.kind === 'titles'}<a class="hb-btn" href={to(`/library/${d.other_id}`)}>See the other one</a>{:else}<a class="hb-btn" href={to(`/library/${d.title_id}`)}>Open it</a>{/if}
				</div>
			{/each}
		</div>
	</section>
{/if}

<style>
	.sv { scroll-margin-top: 24px; }
	.sv .hb-sect { margin-bottom: 0; }
	.why { max-width: 74ch; margin: 4px 0 14px; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.ok { color: var(--accent-text); font: 500 var(--fs-2)/1.1 var(--font-ui); }
	.more { margin-top: 8px; }
</style>
