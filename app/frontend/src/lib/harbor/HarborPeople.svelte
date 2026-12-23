<!-- Actors and directors (Find): people from what you have, then the ones
     people look up this week. A face opens everything they made. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import type { PersonSummary } from '#lib/ui/people.ts';
	import HarborTide from './HarborTide.svelte';

	type One = Pick<PersonSummary, 'id' | 'name' | 'department' | 'profile'> & { note?: string };
	const DEPTS = [['', 'Everyone'], ['Acting', 'Actors'], ['Directing', 'Directors'], ['Sound', 'Composers']] as const;

	let term = $state('');
	let dept = $state('');
	let popular = $state.raw<One[]>([]);
	let mine = $state.raw<One[]>([]);
	let found = $state.raw<One[] | null>(null);
	let at = $state(0);
	let end = $state(false);
	let busy = $state(true);
	let failed = $state('');
	const words = $derived(term.trim());

	const once = (a: One[], b: One[]) => [...a, ...b.filter((p) => p.profile && !a.some((x) => x.id === p.id))];
	async function more() {
		busy = true;
		failed = '';
		try {
			// Directors are few among them, so a few pages are read at a time.
			for (let i = 0; i < 3 && !end; i++) {
				const r = await api.get<{ people: One[] | null; total_pages: number }>(`/people/popular?page=${at + 1}`);
				at += 1;
				popular = once(popular, r.people ?? []);
				end = at >= Math.min(24, r.total_pages || 1) || !r.people?.length;
			}
		} catch (e) {
			failed = message(e);
		} finally {
			busy = false;
		}
	}
	async function own() {
		try {
			const s = (await api.get<{ shelves: { id: string }[] | null }>('/people/shelves')).shelves ?? [];
			for (const x of s) mine = once(mine, (await api.get<{ people: One[] | null }>(`/people/shelves/${encodeURIComponent(x.id)}`)).people ?? []);
		} catch {
			// The popular ones show without them.
		}
	}
	onMount(() => {
		void more();
		void own();
	});
	$effect(() => {
		const q = words;
		if (q.length < 2) {
			found = null;
			return;
		}
		const ctl = new AbortController();
		const wait = setTimeout(
			() =>
				void api.get<{ people: One[] | null }>(`/people/search?q=${encodeURIComponent(q)}`, ctl.signal).then(
					(r) => ((found = r.people ?? []), (failed = '')),
					(e) => void (ctl.signal.aborted || ((found = []), (failed = message(e))))
				),
			300
		);
		return () => {
			clearTimeout(wait);
			ctl.abort();
		};
	});
	const of = (list: One[]) => list.filter((p) => !dept || p.department === dept);
	const JOB: Record<string, string> = { Acting: 'Actor', Directing: 'Director', Sound: 'Composer', Writing: 'Writer', Production: 'Producer' };
	const own8 = $derived(of(mine).slice(0, 24));
	const rest = $derived(of(popular).filter((p) => !own8.some((x) => x.id === p.id)));
</script>

{#snippet wall(list: One[], label: string)}
	<div class="faces" role="group" aria-label={label}>
		{#each list as p (p.id)}
			<a href={to(`/people/${encodeURIComponent(p.id)}`)}><HarborTide src={p.profile} name={p.name} width={148} /><b>{p.name}</b><small>{p.note || JOB[p.department ?? ''] || p.department || ''}</small></a>
		{/each}
	</div>
{/snippet}

<label class="hb-find name"><Icon name="search" size={18} /><input bind:value={term} type="text" enterkeyhint="search" placeholder="A name" aria-label="Find a person" autocomplete="off" spellcheck="false" />{#if term}<button type="button" class="hb-ib" onclick={() => (term = '')} aria-label="Clear"><Icon name="x" size={18} /></button>{/if}</label>
<div class="who" role="group" aria-label="Who to show">
	{#each DEPTS as [id, name] (id)}<button type="button" aria-pressed={dept === id} onclick={() => (dept = id)}>{name}</button>{/each}
</div>

{#if words.length > 1}
	{#if found && of(found).length}{@render wall(of(found), 'People with that name')}
	{:else}<p class="hb-empty">{found ? failed || 'Nobody by that name. Try fewer letters.' : 'Looking…'}</p>{/if}
{:else}
	{#if own8.length}<h2 class="hb-sect">In what you have</h2>{@render wall(own8, 'People in what you have')}{/if}
	{#if rest.length}<h2 class="hb-sect">People are looking up</h2>{@render wall(rest, 'People others look up')}{/if}
	{#if failed && !rest.length}<div class="hb-empty"><b>The list of people did not load</b>{failed} <button type="button" class="hb-btn" onclick={() => void more()}>Try again</button></div>
	{:else if busy}<p class="hb-empty">Reading…</p>
	{:else if !end}<button type="button" class="hb-btn load" onclick={() => void more()}>Show more</button>{/if}
{/if}

<style>
	.name { width: 100%; }
	.name .hb-ib { margin-inline-end: -10px; }
	.who { display: flex; gap: 8px; margin: 14px 0 20px; overflow-x: auto; scrollbar-width: none; }
	.who button { flex: none; height: 36px; padding: 0 13px; border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text); font: 400 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.who button:hover { background: var(--surface-2); }
	.who button[aria-pressed='true'] { background: var(--accent-fill); color: var(--accent-ink); font-weight: 500; }
	.faces { display: grid; grid-template-columns: repeat(auto-fill, minmax(clamp(104px, 10vw, 132px), 1fr)); gap: 20px 16px; font-family: var(--font-ui); }
	.faces a { min-width: 0; border-radius: var(--r-cover); color: var(--text); text-decoration: none; }
	.faces a:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.faces b { display: block; margin-top: 9px; font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	.faces small { display: block; margin-top: 1px; color: var(--text-muted); font: 400 var(--fs-2)/1.35 var(--font-ui); }
	.load { margin-top: 22px; }
	.faces a:focus-visible, .who button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 767px) { .who button { height: 42px; } }
</style>
