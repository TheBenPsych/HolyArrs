<!-- Harbor's side menu (redesign 4, R5, picked by Ben 2026-12-21). The Harbor
     mark, one "Find or ask" box (Ctrl K), then Home, Discover, Requests,
     Downloads and Calendar. The Library is one row that folds open and shut
     (remembered on this device); History under it; Tower and Settings at the
     bottom, then you, the bell and the day / night button. The menu is the
     same colour as the page, with no line between them. On tablets (narrower
     than 1280 px) it shows icons only; phones use the tab bar instead. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import HarborSay from './HarborSay.svelte';
	import HarborSearch from './HarborSearch.svelte';
	import { openSearch } from './search.svelte.ts';
	import { LIBRARY_ROWS, type RowId, type SideMenu, type SideRow } from './sidemenu.ts';

	let {
		menu,
		here,
		link,
		brandHref,
		searchKey,
		collapsed = false,
		night = true,
		onlook,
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
		/** The night colours are on now. */
		night?: boolean;
		/** Switches between night and day. Left out in the retro themes, which are always light. */
		onlook?: () => void;
		/** You and the bell, at the very bottom. */
		account?: Snippet;
	} = $props();

	const DOT_WORD = { red: 'something is wrong', amber: 'needs a look', green: 'all fine' } as const;

	// The Library folds; the choice is kept on this device. Icons only: always open, there is no word to press.
	const FOLD_KEY = 'harbor.menu.library';
	let folded = $state(readFold());
	function readFold(): boolean {
		try {
			return localStorage.getItem(FOLD_KEY) === 'shut';
		} catch {
			return false;
		}
	}
	function fold() {
		folded = !folded;
		try {
			localStorage.setItem(FOLD_KEY, folded ? 'shut' : 'open');
		} catch {
			// Private windows: it lasts this visit.
		}
	}
	const inLibrary = $derived(!!here && LIBRARY_ROWS.includes(here));
</script>

{#snippet row(r: SideRow, sub = false)}
	<li>
		<a href={link(r.href)} class="ni" class:sub class:on={here === r.id} style:--c="var(--accent)" aria-current={here === r.id ? 'page' : undefined} title={collapsed ? r.label : undefined} data-testid="side-{r.id}">
			<Icon name={r.icon as IconName} size={sub ? 17 : 19} />
			<span class="t">{r.label}</span>
			{#if r.badge}<em class="count" class:need={r.id === 'requests'} aria-label={r.badgeLabel ?? `${r.badge} new`}>{r.badge > 99 ? '99+' : r.badge}</em>
			{:else if r.dot && r.dot !== 'green'}<i class="dot {r.dot}" role="img" aria-label="{r.label}: {DOT_WORD[r.dot]}"></i>{/if}
		</a>
	</li>
{/snippet}

<aside class="harbor-side" class:collapsed data-testid="harbor-side">
	<a class="brand" href={brandHref} aria-label="Harbor, Home">
		<span class="mk" aria-hidden="true"></span><span class="t">Harbor</span>
	</a>
	<button type="button" class="sbox" onclick={() => openSearch()} aria-haspopup="dialog" title={collapsed ? 'Find or ask' : undefined} data-testid="harbor-search-pill">
		<Icon name="search" size={17} /><span class="t">Find or ask</span><kbd>{searchKey}</kbd>
	</button>
	<nav class="groups" aria-label="Places">
		{#each menu.groups as g (g.id)}
			{#if g.id === 'library' && !collapsed}
				<button type="button" class="ni fold" class:on={folded && inLibrary} style:--c="var(--accent)" aria-expanded={!folded} onclick={fold} data-testid="side-library">
					<Icon name="library" size={19} /><span class="t">{g.label}</span><span class="chev" aria-hidden="true"><Icon name="chevronRight" size={15} /></span>
				</button>
			{/if}
			{#if g.id !== 'library' || collapsed || !folded}
				<ul>
					{#each g.rows as r (r.id)}{@render row(r, g.id === 'library' && !collapsed)}{/each}
				</ul>
			{/if}
		{/each}
		<span class="spacer"></span>
		<ul class="bottom">
			{#each menu.bottom as r (r.id)}{@render row(r)}{/each}
		</ul>
	</nav>
	{#if account}
		<div class="me">
			{@render account()}
			{#if onlook}<button type="button" class="look" onclick={onlook} aria-label={night ? 'Switch to day colours' : 'Switch to night colours'} title={night ? 'Day colours' : 'Night colours'} data-testid="side-look"><Icon name={night ? 'sun' : 'moon'} size={18} /></button>{/if}
		</div>
	{/if}
</aside>
<HarborSearch />
<HarborSay />

<style>
	.harbor-side {
		position: fixed; inset-block: 0; inset-inline-start: 0; z-index: 40;
		width: var(--sidebar-expanded); display: flex; flex-direction: column; gap: 2px;
		padding: calc(20px + env(safe-area-inset-top)) 12px 10px 14px;
		background: var(--sidebar-solid);
		overflow-y: auto; scrollbar-width: thin; scrollbar-color: var(--line) transparent;
	}
	.harbor-side.collapsed { width: var(--sidebar-collapsed); padding-inline: 10px; }
	@media (max-width: 767px) { .harbor-side { display: none; } }

	.brand { display: flex; align-items: center; gap: 10px; padding: 2px 10px 16px; color: var(--text); text-decoration: none; font: 600 var(--fs-4)/1 var(--font-ui); }
	.brand .t { text-transform: none; letter-spacing: 0; font: inherit; }
	.brand:focus-visible { outline: none; box-shadow: var(--focus-ring); border-radius: var(--r-b); }
	.mk { width: 30px; height: 30px; flex: none; display: grid; place-items: center; border-radius: var(--r-cover); background: var(--accent); }
	.mk::after { content: ''; width: 9px; height: 16px; background: var(--sidebar-solid); clip-path: polygon(50% 0, 100% 50%, 50% 100%, 0 50%); }

	.sbox {
		display: flex; align-items: center; gap: 10px; height: 42px; margin: 0 0 12px; padding: 0 12px;
		border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text-muted);
		font: 400 var(--fs-2)/1.4 var(--font-ui); cursor: pointer; text-align: start;
	}
	.sbox .t { flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.sbox kbd { font: 400 var(--fs-1)/1.3 var(--font-ui); color: var(--text-faint); }
	.sbox:hover { color: var(--text); }
	.sbox:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	/* Grows, never shrinks: on a short screen the whole menu scrolls instead of rows sliding under you and the bell. */
	.harbor-side > :global(*) { flex-shrink: 0; }
	.groups { flex: 1 0 auto; display: flex; flex-direction: column; gap: 2px; }
	ul { display: flex; flex-direction: column; gap: 2px; list-style: none; margin: 0; padding: 0; }
	.spacer { flex: 1; min-height: 16px; }

	.ni {
		display: flex; align-items: center; gap: 12px; width: 100%; height: 40px; padding: 0 12px; border: 0; border-radius: var(--r-b);
		background: none; color: var(--text-muted); text-decoration: none; text-align: start; font: 400 var(--fs-2)/1.4 var(--font-ui); cursor: pointer;
		transition: background-color var(--dur-fast, var(--speed-out)) var(--ease-out, ease), color var(--dur-fast, var(--speed-out)) var(--ease-out, ease);
	}
	.ni.sub { height: 34px; padding-inline-start: 27px; gap: 10px; }
	.ni :global(.icon) { color: inherit; flex: none; }
	.ni .t { flex: 1; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.ni:hover { background: var(--surface-1); color: var(--text); }
	.ni.on { background: var(--surface-2); color: var(--text); font-weight: 500; }
	.ni.on :global(.icon) { color: var(--c); }
	.ni:focus-visible, .look:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.chev { display: grid; transition: transform var(--speed-in) ease; }
	.fold[aria-expanded='true'] .chev { transform: rotate(90deg); }
	/* Water: moving. Lamp: waits for you. */
	.count { font-style: normal; min-width: 22px; height: 22px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-pill); background: var(--accent-soft); color: var(--accent-text); font: 600 var(--fs-1)/1 var(--font-ui); }
	.count.need { background: var(--wait); color: var(--on-signal); }
	.dot { width: 8px; height: 8px; border-radius: 50%; flex: none; }
	.dot.red { background: var(--fail); }
	.dot.amber { background: var(--wait); }

	.me { display: flex; align-items: center; gap: 2px; margin-top: 8px; padding: 6px 0 0; }
	.look { width: 36px; height: 36px; flex: none; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: none; color: var(--text-muted); cursor: pointer; }
	.look:hover { background: var(--surface-1); color: var(--text); }

	/* Tablets: icons only. */
	.collapsed .t, .collapsed kbd { display: none; }
	.collapsed .brand { padding-inline: 8px; justify-content: center; }
	.collapsed .sbox { justify-content: center; padding: 0; }
	.collapsed .ni { justify-content: center; padding: 0; position: relative; }
	.collapsed .count, .collapsed .dot { position: absolute; top: 3px; right: 4px; }
	.collapsed .count { min-width: 17px; height: 17px; padding: 0 4px; }
	.collapsed .me { flex-direction: column; }
	@media (prefers-reduced-motion: reduce) { .chev { transition: none; } }
</style>
