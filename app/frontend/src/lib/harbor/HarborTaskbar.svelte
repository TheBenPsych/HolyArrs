<!-- The bottom start bar for Harbor's retro themes (Harbor 95 and Harbor Glass,
     Ben 2026-12-01). Only drawn while one of those themes is on, and only on
     tablets and computers (phones keep their tab bar). The Harbor button opens
     a menu of every place in the side menu; the middle shows the page you are
     on; the right shows Tower's light and the time. Design: the "Harbor 95"
     and "Harbor Glass" look pages. -->
<script lang="ts">
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import type { RowId, SideMenu, SideRow } from './sidemenu.ts';

	let {
		menu,
		here,
		link,
		title
	}: {
		menu: SideMenu;
		here: RowId | null;
		link: (href: string) => string;
		/** The page you are on, for the middle button. */
		title: string;
	} = $props();

	let open = $state(false);
	let now = $state(new Date());
	let bar = $state<HTMLElement>();

	const rows = $derived<SideRow[]>([...menu.groups.flatMap((g) => g.rows), ...menu.bottom]);
	const tower = $derived(menu.bottom.find((r) => r.id === 'tower'));
	const time = $derived(now.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' }));

	$effect(() => {
		const id = setInterval(() => (now = new Date()), 20_000);
		return () => clearInterval(id);
	});

	$effect(() => {
		if (!open) return;
		const away = (e: PointerEvent) => {
			if (bar && !bar.contains(e.target as Node)) open = false;
		};
		const esc = (e: KeyboardEvent) => {
			if (e.key === 'Escape') open = false;
		};
		document.addEventListener('pointerdown', away);
		document.addEventListener('keydown', esc);
		return () => {
			document.removeEventListener('pointerdown', away);
			document.removeEventListener('keydown', esc);
		};
	});
</script>

<div class="harbor-taskbar" bind:this={bar} data-testid="harbor-taskbar">
	{#if open}
		<nav class="start-menu" aria-label="All places">
			<div class="side" aria-hidden="true"><b>Harbor</b></div>
			<ul>
				{#each rows as r (r.id)}
					<li><a href={link(r.href)} class:on={here === r.id} onclick={() => (open = false)}><Icon name={r.icon as IconName} size={16} /><span>{r.label}</span>{#if r.badge}<em>{r.badge > 99 ? '99+' : r.badge}</em>{/if}</a></li>
				{/each}
			</ul>
		</nav>
	{/if}
	<button type="button" class="start" class:on={open} aria-expanded={open} aria-haspopup="true" onclick={() => (open = !open)}>
		<span class="mk" aria-hidden="true"></span><span class="t">Harbor</span>
	</button>
	<span class="task" title={title}><span class="mk" aria-hidden="true"></span><span class="t">Harbor - {title}</span></span>
	<span class="tray">
		{#if tower?.dot}<i class="dot {tower.dot}" role="img" aria-label="Tower: {tower.dot === 'green' ? 'all fine' : tower.dot === 'red' ? 'something is wrong' : 'needs a look'}"></i>{/if}
		<time>{time}</time>
	</span>
</div>

<style>
	/* The two themes paint this bar in lib/harbor/harbor-skins.css; here only the layout. */
	.harbor-taskbar {
		position: fixed; inset-inline: 0; bottom: 0; z-index: 60; height: var(--taskbar, 40px);
		display: none; align-items: center; gap: 6px; padding: 3px max(6px, env(safe-area-inset-right)) 3px max(6px, env(safe-area-inset-left));
	}
	:global(html[data-skin]) .harbor-taskbar { display: flex; }
	@media (max-width: 767px) { :global(html[data-skin]) .harbor-taskbar { display: none; } }
	.start, .task { display: inline-flex; align-items: center; gap: 6px; min-width: 0; white-space: nowrap; cursor: pointer; }
	.task { flex: 0 1 220px; cursor: default; overflow: hidden; }
	.task .t { overflow: hidden; text-overflow: ellipsis; }
	.tray { margin-inline-start: auto; display: inline-flex; align-items: center; gap: 10px; padding: 0 10px; height: 100%; font-variant-numeric: tabular-nums; }
	.dot { width: 9px; height: 9px; display: inline-block; }
	.dot.red { background: var(--fail); } .dot.amber { background: var(--wait); } .dot.green { background: var(--ok); }
	.start-menu { position: absolute; bottom: calc(100% + 2px); inset-inline-start: 4px; width: 260px; max-height: min(560px, calc(100dvh - 60px)); display: flex; }
	.start-menu ul { flex: 1; list-style: none; margin: 0; padding: 3px; overflow-y: auto; }
	.start-menu a { display: flex; align-items: center; gap: 10px; padding: 6px 10px; color: inherit; text-decoration: none; }
	.start-menu a span { flex: 1; }
	.start-menu a em { font-style: normal; font-size: 11px; padding: 0 5px; }
	.mk { width: 18px; height: 18px; flex: none; }
</style>
