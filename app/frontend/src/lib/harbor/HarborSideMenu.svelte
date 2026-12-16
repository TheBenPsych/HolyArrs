<!-- Harbor's grouped side menu (redesign 3, concept A, picked by Ben
     2026-11-30). The Harbor mark, the one search (Ctrl K), Home, Discover,
     Requests and Calendar; the Library and Activity groups; Tower (with its
     red or green dot) and Settings at the bottom; then you and the bell.
     Replaces the floating top menu (hooked in routes/+layout.svelte). On
     tablets (narrower than 1280 px) it shows icons only; phones use the tab bar instead. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import HarborSearch from './HarborSearch.svelte';
	import { openSearch } from './search.svelte.ts';
	import type { RowId, SideMenu, SideRow } from './sidemenu.ts';

	let {
		menu,
		here,
		link,
		brandHref,
		searchKey,
		collapsed = false,
		account
	}: {
		menu: SideMenu;
		/** The row this page belongs to. */
		here: RowId | null;
		/** Turns an app path into a link (base path). */
		link: (href: string) => string;
		brandHref: string;
		searchKey: string;
		/** Icons only (tablets). */
		collapsed?: boolean;
		/** You and the bell, at the very bottom. */
		account?: Snippet;
	} = $props();

	const DOT_WORD = { red: 'something is wrong', amber: 'needs a look', green: 'all fine' } as const;
</script>

{#snippet row(r: SideRow)}
	<li>
		<a href={link(r.href)} class="ni" class:on={here === r.id} style:--c="var(--sea-{r.id})" aria-current={here === r.id ? 'page' : undefined} title={collapsed ? r.label : undefined} data-testid="side-{r.id}">
			<Icon name={r.icon as IconName} size={19} />
			<span class="t">{r.label}</span>
			{#if r.badge}<em class="count" aria-label={r.badgeLabel ?? `${r.badge} new`}>{r.badge > 99 ? '99+' : r.badge}</em>
			{:else if r.dot}<i class="dot {r.dot}" role="img" aria-label="{r.label}: {DOT_WORD[r.dot]}"></i>{/if}
		</a>
	</li>
{/snippet}

<aside class="harbor-side" class:collapsed data-testid="harbor-side">
	<a class="brand" href={brandHref} aria-label="Harbor, Home">
		<span class="mk" aria-hidden="true"></span><span class="t">Harbor</span>
	</a>
	<button type="button" class="sbox" onclick={() => openSearch()} aria-haspopup="dialog" title={collapsed ? 'Search everything' : undefined} data-testid="harbor-search-pill">
		<Icon name="search" size={16} /><span class="t">Search everything</span><kbd>{searchKey}</kbd>
	</button>
	<nav class="groups" aria-label="Places">
		{#each menu.groups as g (g.id)}
			{#if g.label}<h2 class="ng">{collapsed ? '' : g.label}</h2>{/if}
			<ul>
				{#each g.rows as r (r.id)}{@render row(r)}{/each}
			</ul>
		{/each}
		<span class="spacer"></span>
		<ul class="bottom">
			{#each menu.bottom as r (r.id)}{@render row(r)}{/each}
		</ul>
	</nav>
	{#if account}<div class="me">{@render account()}</div>{/if}
</aside>
<HarborSearch />

<style>
	.harbor-side {
		position: fixed; inset-block: 0; inset-inline-start: 0; z-index: 40;
		width: var(--sidebar-expanded); display: flex; flex-direction: column; gap: 2px;
		padding: calc(16px + env(safe-area-inset-top)) 12px 8px;
		background: var(--sidebar-solid); border-inline-end: 1px solid var(--line);
		overflow-y: auto; scrollbar-width: thin;
	}
	.harbor-side.collapsed { width: var(--sidebar-collapsed); padding-inline: 10px; }
	@media (max-width: 767px) { .harbor-side { display: none; } }

	.brand { display: flex; align-items: center; gap: 10px; padding: 2px 8px 14px; color: var(--text); text-decoration: none; font: 600 var(--fs-3)/1 var(--font-ui); }
	.brand .t { text-transform: none; letter-spacing: 0; font: inherit; }
	.brand:focus-visible { outline: none; box-shadow: var(--focus-ring); border-radius: var(--r-b); }
	.mk { width: 28px; height: 28px; flex: none; display: grid; place-items: center; border-radius: var(--r-b); background: var(--accent); }
	.mk::after { content: ''; width: 8px; height: 16px; background: #fff; clip-path: polygon(50% 0, 100% 50%, 50% 100%, 0 50%); }

	.sbox {
		display: flex; align-items: center; gap: 8px; height: 36px; margin: 0 0 10px; padding: 0 8px 0 10px;
		border: 1px solid var(--line-strong); border-radius: var(--r-b); background: transparent; color: var(--text-faint);
		font: 400 var(--fs-2)/1 var(--font-ui); cursor: pointer; text-align: start;
	}
	.sbox .t { flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.sbox kbd { padding: 2px 6px; border: 1px solid var(--line-strong); border-radius: var(--r-s); font: 500 var(--fs-1)/1.3 var(--font-ui); color: var(--text-faint); }
	.sbox:hover { color: var(--text-muted); border-color: var(--text-faint); }
	.sbox:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	/* Grows, never shrinks: on a short screen the whole menu scrolls instead of rows sliding under you and the bell. */
	.harbor-side > :global(*) { flex-shrink: 0; }
	.groups { flex: 1 0 auto; display: flex; flex-direction: column; }
	ul { display: flex; flex-direction: column; gap: 2px; list-style: none; margin: 0; padding: 0; }
	.ng { margin: 0; padding: 16px 10px 6px; font: 600 var(--fs-1)/1 var(--font-ui); letter-spacing: 0.08em; text-transform: uppercase; color: var(--text-faint); min-height: 33px; }
	.spacer { flex: 1; min-height: 16px; }

	.ni {
		display: flex; align-items: center; gap: 10px; height: 36px; padding: 0 10px; border-radius: var(--r-b);
		color: var(--text-muted); text-decoration: none; font: 500 var(--fs-2)/1 var(--font-ui);
		transition: background-color var(--dur-fast, var(--speed-out)) var(--ease-out, ease), color var(--dur-fast, var(--speed-out)) var(--ease-out, ease);
	}
	.ni :global(.icon) { color: var(--c); flex: none; }
	.ni .t { flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.ni:hover { background: var(--surface-2); color: var(--text); }
	.ni.on { background: color-mix(in srgb, var(--c) 16%, transparent); color: var(--text); }
	.ni:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.count { font-style: normal; min-width: 20px; height: 20px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-pill); background: var(--c); color: #0b0d10; font: 600 var(--fs-1)/1 var(--font-ui); }
	.dot { width: 8px; height: 8px; border-radius: 50%; flex: none; }
	.dot.red { background: var(--fail); }
	.dot.amber { background: var(--wait); }
	.dot.green { background: var(--ok); }

	.me { display: flex; align-items: center; gap: 6px; margin-top: 8px; padding: 8px 2px 0; border-top: 1px solid var(--line); }

	/* Tablets: icons only. */
	.collapsed .t, .collapsed kbd { display: none; }
	.collapsed .brand { padding-inline: 8px; justify-content: center; }
	.collapsed .sbox { justify-content: center; padding: 0; }
	.collapsed .ni { justify-content: center; padding: 0; position: relative; }
	.collapsed .count, .collapsed .dot { position: absolute; top: 3px; right: 4px; }
	.collapsed .count { min-width: 16px; height: 16px; font-size: 10px; padding: 0 4px; }
	.collapsed .me { flex-direction: column; }
</style>
