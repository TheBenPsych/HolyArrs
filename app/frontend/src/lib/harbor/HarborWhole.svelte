<!-- Whole collections (Find): movie series you have a part of, the closest to
     whole first. One press gets the rest, with Undo; a cover opens that movie. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, message } from '#lib/core/api.ts';
	import { detailPath, to } from '#lib/core/paths.ts';
	import type { DItem } from './discover.ts';
	import { coverOf } from './finding.ts';
	import type { Getting } from './getting.svelte.ts';
	import HarborTide from './HarborTide.svelte';

	let { getting }: { getting: Getting } = $props();

	interface Whole { id: string; name: string; owned: number; total: number; missing: DItem[] }
	let list = $state.raw<Whole[] | null>(null);
	let failed = $state('');
	async function load() {
		failed = '';
		try {
			list = (await api.get<{ collections: Whole[] | null }>('/harbor/finish')).collections ?? [];
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	const open = (s: Whole) => s.missing.map(coverOf).filter((c) => c.was === 'new' && !getting.mine.has(c.key));
	const taken = $derived((list ?? []).filter((s) => s.missing.some((m) => getting.mine.has(coverOf(m).key))).map((s) => s.id));
	function rest(s: Whole) {
		const [first, ...more] = open(s);
		if (first) void getting.get(first, { also: more.map((c) => c.tmdb!).filter(Boolean) });
	}
</script>

{#if failed}
	<div class="hb-empty"><b>Angler could not read your movie series</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
{:else if !list}
	<p class="hb-empty">Reading your movie series…</p>
{:else if !list.length}
	<div class="hb-empty"><b>Nothing to finish</b>Every movie series you have a part of is whole, or Angler is still reading them. Look again in a few minutes.</div>
{:else}
	<div class="all" data-testid="find-collections">
		{#each list as s (s.id)}
			{@const left = open(s)}
			<article>
				<div class="w">
					<b>{s.name.replace(/ Collection$/i, '')}</b>
					<small>{s.owned} of {s.total} here</small>
					{#if taken.includes(s.id)}<span class="ok">On its way</span>
					{:else if left.length && getting.mayGet}<button type="button" class="hb-btn" onclick={() => rest(s)} aria-label="{getting.manager ? 'Get' : 'Ask for'} the rest of {s.name}">{getting.manager ? 'Get' : 'Ask for'} {left.length === 1 ? 'the last one' : `the other ${left.length}`}</button>
					{:else if !left.length}<span class="ok">Asked for</span>{/if}
				</div>
				<div class="cs">
					{#each s.missing.slice(0, 4) as m (m.tmdb_id)}<a href={to(detailPath('movie', m.tmdb_id))} title={m.year ? `${m.name} (${m.year})` : m.name} aria-label={m.name}><HarborTide src={m.poster} name={m.name} width={72} /></a>{/each}
					{#if s.missing.length > 4}<span>+{s.missing.length - 4}</span>{/if}
				</div>
			</article>
		{/each}
	</div>
{/if}

<style>
	.all { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 440px), 1fr)); gap: 12px; font-family: var(--font-ui); }
	article { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 18px; min-width: 0; padding: 16px; border-radius: var(--r-c); background: var(--surface-1); }
	.w { flex: 1 1 130px; min-width: 0; display: flex; flex-direction: column; align-items: flex-start; }
	b { color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	small { margin-top: 3px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.w .hb-btn { margin-top: auto; }
	.ok { margin-top: auto; color: var(--ok-text); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.cs { display: flex; align-items: center; gap: 8px; min-width: 0; }
	.cs a { width: 66px; flex: 0 1 66px; min-width: 0; border-radius: var(--r-cover); }
	.cs a:hover { outline: 2px solid var(--line-strong); outline-offset: 2px; }
	.cs a:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.cs span { color: var(--text-muted); font: 400 var(--fs-2)/1 var(--font-ui); }
	@media (max-width: 767px) { .w .hb-btn, .w .ok { margin-top: 12px; } }
</style>
