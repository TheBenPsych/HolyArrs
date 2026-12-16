<!-- Harbor Tidy: the space savers list and the doubles finder (redesign 3,
     picked later). Space savers are copies bigger than the shrinker's size
     goal that it hasn't made smaller yet: "Shrink these first" moves them to
     the front of its line, and copies it can't shrink much (already x265 or
     AV1) offer Choose a smaller copy on the title page instead. Doubles are
     two files for one movie or episode, or one title added twice; Harbor
     never removes them by itself. Only reads, apart from Shrink these first. -->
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
	<div class="sv" id="space-savers" data-testid="harbor-space-savers">
		<div class="sv-head">
			<h2>Space savers <span class="n">about {gb(savable)} to win back</span></h2>
		</div>
		<p class="why">Copies bigger than the shrinker's size goal that it hasn't made smaller yet, biggest win first. Shrink these first moves them to the front of its line. Ones already in a small format can't shrink much, so get a smaller copy instead.</p>
		<ul>
			{#each allSavers ? savers : savers.slice(0, 12) as s (s.title_id)}
				<li>
					<a class="nm" href={to(`/library/${s.title_id}`)}>{s.name}</a>
					<span class="q">{s.files > 1 ? `${s.files} files · ` : ''}{gb(s.size)} · save ~{gb(Math.max(0, s.could_save))}</span>
					{#if !s.can_shrink}
						<a class="find" href={to(`/library/${s.title_id}`)}>Choose a smaller copy</a>
					{:else if s.asked}
						<span class="q ok">First in line</span>
					{:else}
						<button class="find" type="button" disabled={busy[s.title_id] || !shrinker} title={shrinker ? '' : "Harbor can't reach the shrinker yet"} onclick={() => first(s)}>{busy[s.title_id] ? 'Asking…' : 'Shrink these first'}</button>
					{/if}
				</li>
			{/each}
		</ul>
		{#if savers.length > 12 && !allSavers}
			<button class="more" type="button" onclick={() => (allSavers = true)}>Show all {savers.length}</button>
		{/if}
	</div>
{/if}

{#if doubles.length}
	<div class="sv" id="doubles" data-testid="harbor-doubles">
		<div class="sv-head">
			<h2>Doubles <span class="n">{doubles.length}{spare ? ` · ${gb(spare)} spare` : ''}</span></h2>
		</div>
		<p class="why">The same movie or episode held twice. Harbor never removes these by itself: open the title, keep the copy you want and remove the other. Removed files wait in the recycle bin for 7 days.</p>
		<ul>
			{#each doubles as d (`${d.kind}:${d.title_id}:${d.what}`)}
				<li>
					<a class="nm" href={to(`/library/${d.title_id}`)}>{d.name}{d.what && d.kind === 'copies' && d.what !== 'the movie' ? ` · ${d.what}` : ''}</a>
					{#if d.kind === 'titles'}
						<span class="q">added twice</span>
						<a class="find" href={to(`/library/${d.other_id}`)}>See the other one</a>
					{:else}
						<span class="q" title={d.files.map((f) => f.name).join('\n')}>{d.files.length} copies · {d.files.map((f) => gb(f.size)).join(' + ')}</span>
						<a class="find" href={to(`/library/${d.title_id}`)}>Open it</a>
					{/if}
				</li>
			{/each}
		</ul>
	</div>
{/if}

<style>
	.sv { display: grid; gap: 8px; margin-top: 8px; }
	.sv-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px; }
	.sv h2 { margin: 0; font: 600 var(--fs-4)/1.2 var(--font-display); color: var(--text); }
	.sv .n { font: 600 var(--fs-2)/1 var(--font-ui); color: var(--text-muted); }
	.why { margin: 0; font: 500 var(--fs-2)/1.4 var(--font-ui); color: var(--text-muted); }
	.sv ul { display: grid; gap: 6px; margin: 4px 0 0; padding: 0; list-style: none; }
	.sv li { display: grid; grid-template-columns: 1fr auto auto; align-items: center; gap: 12px; padding: 8px 12px; border: 1px solid var(--line); border-radius: var(--r-b); background: var(--surface-1); }
	.nm { overflow: hidden; color: var(--text); font: 600 var(--fs-2)/1.25 var(--font-ui); text-decoration: none; text-overflow: ellipsis; white-space: nowrap; }
	.nm:hover { color: var(--accent-text); }
	.q { font: 600 var(--fs-1)/1 var(--font-ui); color: var(--text-muted); white-space: nowrap; }
	.q.ok { color: var(--good, var(--accent-text)); }
	.find, .more { display: inline-flex; align-items: center; height: 30px; padding: 0 12px; border: 1px solid var(--line); border-radius: var(--r-b); background: var(--surface-2, var(--surface-1)); color: var(--text); font: 600 var(--fs-2)/1 var(--font-ui); cursor: pointer; text-decoration: none; white-space: nowrap; }
	.find:disabled { opacity: 0.6; cursor: default; }
	.more { justify-self: start; }
	@media (max-width: 767px) {
		.sv li { grid-template-columns: 1fr auto; }
		.find { grid-column: 1 / -1; justify-self: start; }
	}
</style>
