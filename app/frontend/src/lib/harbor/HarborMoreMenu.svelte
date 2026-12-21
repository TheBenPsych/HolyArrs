<!-- Harbor's phone More menu (redesign 4, R5, Ben 2026-12-21). First the
     "Find or ask" box (phones had no way to reach it), then the places that are
     not on the tab bar: the Library, Calendar and History, Tower and Settings.
     Each row is a big tap target, with a count when there is one, and Tower
     says how many problems it has. -->
<script lang="ts">
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { moreGroups } from './sidemenu.ts';
	import { openSearch } from './search.svelte.ts';
	import type { RowId, SideMenu, SideRow } from './sidemenu.ts';

	let {
		menu,
		here,
		link,
		towerProblems = 0,
		onpick
	}: {
		menu: SideMenu;
		here: RowId | null;
		link: (href: string) => string;
		/** Red and amber lines on Tower now. */
		towerProblems?: number;
		onpick?: () => void;
	} = $props();

	const groups = $derived(moreGroups(menu));
</script>

{#snippet line(r: SideRow)}
	<li>
		<a href={link(r.href)} class="row" class:on={here === r.id} style:--c="var(--accent)" aria-current={here === r.id ? 'page' : undefined} onclick={() => onpick?.()} data-testid="more-{r.id}">
			<span class="tile" aria-hidden="true"><Icon name={r.icon as IconName} size={18} /></span>
			<span class="t">{r.label}</span>
			{#if r.id === 'tower' && towerProblems > 0}
				<span class="prob" class:amber={r.dot === 'amber'}><i></i>{towerProblems === 1 ? '1 problem' : `${towerProblems} problems`}</span>
			{:else if r.badge}
				<em class="count" aria-label={r.badgeLabel ?? `${r.badge} new`}>{r.badge > 99 ? '99+' : r.badge}</em>
			{/if}
			<span class="chev" aria-hidden="true"><Icon name="chevronRight" size={16} /></span>
		</a>
	</li>
{/snippet}

<div class="harbor-more" data-testid="harbor-more">
	<button type="button" class="find" onclick={() => (onpick?.(), openSearch())} data-testid="more-find"><Icon name="search" size={18} />Find or ask</button>
	{#each groups as g (g.id)}
		<section>
			{#if g.label}<h3>{g.label}</h3>{/if}
			<ul class="card">
				{#each g.rows as r (r.id)}{@render line(r)}{/each}
			</ul>
		</section>
	{/each}
</div>

<style>
	.harbor-more { display: flex; flex-direction: column; gap: 18px; }
	h3 { margin: 0 0 8px; padding: 0 2px; font: 500 var(--fs-2)/1.2 var(--font-ui); color: var(--text-muted); }
	.find { display: flex; align-items: center; gap: 12px; min-height: 48px; padding: 0 16px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text-muted); font: 400 var(--fs-3)/1 var(--font-ui); text-align: start; cursor: pointer; }
	.find:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.card { list-style: none; margin: 0; padding: 0; border-radius: var(--r-c); background: var(--surface-2); overflow: hidden; }
	.card li + li { border-top: 1px solid var(--line); }
	.row { display: flex; align-items: center; gap: 14px; min-height: 52px; padding: 0 14px; color: var(--text); text-decoration: none; font: 500 var(--fs-3)/1.2 var(--font-ui); }
	.row:hover, .row.on { background: var(--surface-3); }
	.row:focus-visible { outline: none; box-shadow: inset var(--focus-ring); }
	.tile { width: 30px; height: 30px; flex: none; display: grid; place-items: center; border-radius: var(--r-b); color: var(--c); }
	.t { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.count { font-style: normal; min-width: 22px; height: 22px; padding: 0 7px; display: grid; place-items: center; border-radius: var(--r-pill); background: var(--c); color: var(--on-signal); font: 600 var(--fs-1)/1 var(--font-ui); }
	.prob { display: inline-flex; align-items: center; gap: 7px; color: var(--fail); font: 500 var(--fs-2)/1 var(--font-ui); }
	.prob i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
	.prob.amber { color: var(--wait); }
	.chev { color: var(--text-faint); display: grid; }
</style>
