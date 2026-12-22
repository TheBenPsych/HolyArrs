<!-- Harbor's Settings home (redrawn in redesign 4, batch 7): one search box,
     what needs a look with the page that fixes it, then every page in its
     group on one screen, each with what it is for. The search is HolyArrs's
     settings search (the page hands the results in) plus the old apps' names.
     "What changed lately" sits at the bottom, with a link to Undo. On a phone
     each group is one row that opens in place (Ben's pick). -->
<script lang="ts">
	import HarborTitle from './HarborTitle.svelte';
	import { onMount } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { settingsFind } from '#lib/core/settings-find.svelte.ts';
	import type { EventPage, EventRecord } from '#lib/core/types.ts';
	import { pageState, settingsNow } from '#lib/alerts/index.ts';
	import { findOldName } from './tower.ts';
	import { CHANGE_KINDS, changeLine, settingsGroups, wasName, whenWords } from './tower-bold.ts';

	interface Page {
		href: string;
		label: string;
		about: string;
		icon: IconName;
	}
	interface Hit {
		key: string;
		label: string;
		where: string;
		href: string;
		icon: IconName;
	}
	let { sections, results }: { sections: Page[]; results: Hit[] } = $props();

	const groups = $derived(settingsGroups(sections));
	const query = $derived(settingsFind.term);
	// Old names that point at a settings page show only when that page is open to this person.
	const old = $derived(findOldName(query).filter((o) => !o.href.startsWith('/settings/') || sections.some((s) => o.href.split('#')[0] === s.href)));
	const answer = $derived(settingsNow.answer);
	// What has to be put right, each with the page that does it.
	const wrong = $derived((answer?.items ?? []).filter((i) => i.severity !== 'info' && sections.some((s) => s.href === i.href)));
	const stateOf = (href: string) => (answer ? pageState(answer, href).state : 'unknown');
	const title = $derived(!wrong.length ? 'Settings' : wrong.length === 1 ? 'One setting needs a look' : `${wrong.length} settings need a look`);
	const labelOf = (href: string) => sections.find((s) => s.href === href)?.label ?? '';

	let changes = $state<EventRecord[] | null>(null);
	const now = Date.now();
	// Phones (part 6, Ben's pick): each group is one row that opens in place.
	let phone = $state(false);
	let opened = $state<string | null>(null);
	onMount(() => {
		const mq = matchMedia('(max-width: 767px)');
		const sync = () => (phone = mq.matches);
		sync();
		mq.addEventListener('change', sync);
		return () => mq.removeEventListener('change', sync);
	});
	// Ctrl K and / go to this page's own search box.
	onMount(() => {
		const key = (e: KeyboardEvent) => {
			const typing = e.target instanceof HTMLElement && (e.target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName));
			if (((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') || (e.key === '/' && !typing)) {
				const box = document.getElementById('harbor-settings-find');
				if (!box) return;
				e.preventDefault();
				box.focus();
			}
		};
		window.addEventListener('keydown', key);
		return () => window.removeEventListener('keydown', key);
	});
	onMount(() => {
		if (!session.can('settings') && !session.can('users')) return;
		api.get<EventPage>(`/events?kind=${CHANGE_KINDS}&limit=6`).then(
			(r) => (changes = r.events ?? []),
			() => (changes = [])
		);
	});
</script>

{#snippet page(s: Page)}
	{@const st = stateOf(s.href)}
	<a class="page" href={to(s.href)} title={wasName(s.href) ? `In the old apps: ${wasName(s.href)}` : undefined}>
		<b>{s.label}{#if st === 'attention'}<i class="dot"><span class="sr-only">, needs a look</span></i>{/if}</b>
		<small class:unset={st === 'unset'}>{st === 'unset' ? 'Not set up yet' : s.about}</small>
	</a>
{/snippet}

<div class="hs" data-testid="harbor-settings">
	<HarborTitle {title} sub="Look for it by any name, also the ones from Sonarr, Radarr and Prowlarr." />
	<div class="find">
		<Icon name="search" size={19} />
		<label class="sr-only" for="harbor-settings-find">Search settings</label>
		<input id="harbor-settings-find" type="search" placeholder="Subtitles, 1080p, root folder…" autocomplete="off" enterkeyhint="search" bind:value={settingsFind.term} data-testid="harbor-settings-find" />
		{#if query}<button type="button" class="hb-ib" aria-label="Clear the search" onclick={() => (settingsFind.term = '')}><Icon name="x" size={17} /></button>{/if}
	</div>

	{#if query.trim()}
		<section class="hb-deck" aria-label="Matching settings">
			{#each results as r (r.key)}
				<div class="hb-row"><a class="g" href={r.href} data-testid="setting-result" onclick={() => (settingsFind.term = '')}><b>{r.label}</b><small>{r.where}</small></a><Icon name="chevronRight" size={17} /></div>
			{/each}
			{#each old as o (o.old)}
				<div class="hb-row"><a class="g" href={to(o.href)} onclick={() => (settingsFind.term = '')}><b>{o.now}</b><small>Called “{o.old}” in the old apps</small></a><Icon name="chevronRight" size={17} /></div>
			{/each}
			{#if !results.length && !old.length}<p class="hb-empty"><b>Nothing called “{query.trim()}”</b>Try one plain word, like “subtitles” or “backup”.</p>{/if}
		</section>
	{:else}
		{#each wrong as w (w.href + w.text)}
			<div class="hb-note wait" data-testid="settings-wrong"><Icon name="alert" size={18} /><span><b>{labelOf(w.href)}.</b> {w.text}</span><a class="hb-btn" href={to(w.href)}>Open</a></div>
		{/each}

		{#if phone}
			<div class="hb-deck" data-testid="settings-phone-groups">
				{#each groups as { group, items } (group.id)}
					{@const on = opened === group.id}
					<section class="pg" class:on>
						<button type="button" aria-expanded={on} onclick={() => (opened = on ? null : group.id)}>
							<Icon name={group.icon} size={20} />
							<span class="g"><b>{group.label}{#if items.some((i) => stateOf(i.href) === 'attention')}<i class="dot"><span class="sr-only">, needs a look</span></i>{/if}</b><small>{group.line}</small></span>
							<Icon name={on ? 'chevronDown' : 'chevronRight'} size={17} />
						</button>
						{#if on}<div class="pages">{#each items as s (s.href)}{@render page(s)}{/each}</div>{/if}
					</section>
				{/each}
			</div>
		{:else}
			<div class="hb-deck index">
				{#each groups as { group, items } (group.id)}
					<section id="group-{group.id}" aria-labelledby="g-{group.id}" data-testid="settings-group">
						<div class="gh"><Icon name={group.icon} size={20} /><div><h2 id="g-{group.id}">{group.label}</h2><p>{group.line}</p></div></div>
						<div class="pages">{#each items as s (s.href)}{@render page(s)}{/each}</div>
					</section>
				{/each}
			</div>
		{/if}

		{#if changes}
			<section class="hb-deck" aria-labelledby="changed-h" data-testid="settings-changes">
				<div class="hb-dh"><h2 id="changed-h">What changed lately</h2><a class="hb-btn q" href={to('/settings/changes')}>All changes and Undo</a></div>
				{#each changes as e (e.ID)}
					<div class="hb-row line"><span class="g">{changeLine(e)}</span><time datetime={e.At}>{whenWords(e.At, now)}</time></div>
				{:else}
					<p class="hb-empty">No settings have changed yet.</p>
				{/each}
			</section>
		{/if}
	{/if}
</div>

<style>
	.hs { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; padding-bottom: 64px; }
	.find { display: flex; align-items: center; gap: 12px; height: 54px; padding: 0 8px 0 20px; border-radius: var(--r-c); background: var(--surface-1); color: var(--text-muted); }
	.find:focus-within { box-shadow: var(--focus-ring); }
	.find input { flex: 1; min-width: 0; height: 100%; border: 0; background: none; color: var(--text); font: 400 var(--fs-3)/1 var(--font-ui); outline: none; }
	.find input::-webkit-search-cancel-button { display: none; }
	.hb-row > :global(svg) { flex: none; color: var(--text-muted); }

	.index { padding-block: 8px; }
	.index section { display: grid; grid-template-columns: minmax(170px, 230px) minmax(0, 1fr); gap: 8px 32px; padding: 18px 0; scroll-margin-top: 20px; }
	.index section + section { border-top: 1px solid var(--line); }
	.gh { display: flex; align-items: flex-start; gap: 12px; padding-top: 8px; }
	.gh :global(svg) { flex: none; margin-top: 2px; color: var(--accent-text); }
	h2 { margin: 0; font: 500 var(--fs-4)/1.3 var(--font-ui); }
	.gh p { margin: 2px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.pages { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: 2px 8px; }
	.page { display: block; min-width: 0; padding: 9px 12px; border-radius: var(--r-b); color: var(--text); text-decoration: none; }
	.page:hover { background: var(--surface-2); }
	.page:focus-visible, .pg button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.page b, .pg b { display: block; font: 500 var(--fs-3)/1.35 var(--font-ui); }
	.page small, .pg small { display: block; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.page small.unset { color: var(--wait-text); }
	.dot { display: inline-block; width: 7px; height: 7px; margin-inline-start: 8px; border-radius: var(--r-pill); background: var(--wait); vertical-align: middle; }
	.line { font: 400 var(--fs-3)/1.4 var(--font-ui); }
	.line time { flex: none; color: var(--text-muted); font-size: var(--fs-2); }

	.pg + .pg { border-top: 1px solid var(--line); }
	.pg button { display: flex; align-items: center; gap: 14px; width: 100%; min-height: 64px; padding: 10px 0; border: 0; background: none; color: var(--text); text-align: start; cursor: pointer; }
	.pg button > :global(svg) { flex: none; color: var(--accent-text); }
	.pg button > :global(svg:last-child) { color: var(--text-muted); }
	.pg .g { flex: 1; min-width: 0; }
	.pg .pages { grid-template-columns: minmax(0, 1fr); margin: 0 0 10px 22px; }
	@media (max-width: 767px) {
		.hs { gap: 14px; padding-bottom: 96px; }
		.hb-note { flex-wrap: wrap; }
		.hb-note > span { flex-basis: calc(100% - 40px); }
		.hb-note .hb-btn { flex: 1 1 100%; }
		.line { flex-wrap: wrap; gap: 0 12px; }
	}
</style>
