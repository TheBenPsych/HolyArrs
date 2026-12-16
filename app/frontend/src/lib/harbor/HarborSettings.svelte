<!-- Harbor's Settings home (redesign 3, part 5): one search box and seven
     groups (Library, Quality, Finding, Downloading, People, Connections,
     Harbor itself). Every page says what it was called in the old apps ("was
     Prowlarr indexers"), and "What changed lately" sits at the bottom with a
     link to the full list with Undo. The search itself is HolyArrs's
     settings search (the page hands the results in), plus the old apps'
     names. Design: harbor-10 screen 7, harbor-11 idea "changes". -->
<script lang="ts">
	import HarborPageHead from './HarborPageHead.svelte';
	import { onMount } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import SettingsTile from '#lib/ui/SettingsTile.svelte';
	import type { Tint } from '#lib/core/settings.ts';
	import { api } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { settingsFind } from '#lib/core/settings-find.svelte.ts';
	import type { EventPage, EventRecord } from '#lib/core/types.ts';
	import { groupState, settingsNow, stateWords } from '#lib/alerts/index.ts';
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
		tint: Tint;
	}
	let { sections, results }: { sections: Page[]; results: Hit[] } = $props();

	const groups = $derived(settingsGroups(sections));
	const query = $derived(settingsFind.term);
	// Old names that point at a settings page show only when that page is open to this person.
	const old = $derived(findOldName(query).filter((o) => !o.href.startsWith('/settings/') || sections.some((s) => o.href.split('#')[0] === s.href)));
	const answer = $derived(settingsNow.answer);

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
	// Harbor finish pass (H9): the top-right search left this page (one search box), so Ctrl K and / go to this one.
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

<div class="harbor-settings" data-testid="harbor-settings">
	<HarborPageHead icon="settings" title="Settings" />
	<div class="find">
		<Icon name="search" size={19} />
		<label class="sr-only" for="harbor-settings-find">Search settings</label>
		<input id="harbor-settings-find" type="search" placeholder="Find a setting, like “subtitles”, “1080p” or “Prowlarr”" autocomplete="off" enterkeyhint="search" bind:value={settingsFind.term} data-testid="harbor-settings-find" />
		{#if query}<button type="button" class="clear" aria-label="Clear the search" onclick={() => (settingsFind.term = '')}><Icon name="x" size={16} /></button>{/if}
	</div>

	{#if query.trim()}
		<section class="results card" aria-label="Matching settings">
			{#if results.length || old.length}
				<ul>
					{#each results as r (r.key)}
						<li>
							<a href={r.href} data-testid="setting-result" onclick={() => (settingsFind.term = '')}>
								<SettingsTile icon={r.icon} tint={r.tint} size="lg" />
								<span class="words"><strong>{r.label}</strong><span>{r.where}</span></span>
								<Icon name="chevronRight" size={16} />
							</a>
						</li>
					{/each}
					{#each old as o (o.old)}
						<li>
							<a href={to(o.href)} onclick={() => (settingsFind.term = '')}>
								<span class="ico"><Icon name="arrow" size={15} /></span>
								<span class="words"><strong>{o.now}</strong><span>Called “{o.old}” in the old apps</span></span>
								<Icon name="chevronRight" size={16} />
							</a>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="none">Nothing called “{query.trim()}”. Try one plain word, like “subtitles” or “backup”.</p>
			{/if}
		</section>
	{:else if phone}
		<ul class="pgroups card" data-testid="settings-phone-groups">
			{#each groups as { group, items } (group.id)}
				{@const gs = answer ? groupState(answer, items.map((i) => i.href)) : null}
				<li class:open={opened === group.id}>
					<button type="button" class="prow" aria-expanded={opened === group.id} onclick={() => (opened = opened === group.id ? null : group.id)}>
						<span class="pic" aria-hidden="true"><Icon name={group.icon} size={18} /></span>
						<span class="pwords"><strong>{group.label}</strong><span>{items.slice(0, 3).map((i) => i.label).join(', ')}</span></span>
						{#if gs && (gs.state === 'attention' || gs.state === 'unset') && stateWords(gs)}<i class="pdot {gs.state === 'attention' ? 'fail' : 'wait'}" title={stateWords(gs)}></i>{/if}
						<span class="pchev" aria-hidden="true"><Icon name={opened === group.id ? 'chevronDown' : 'chevronRight'} size={16} /></span>
					</button>
					{#if opened === group.id}
						<ul class="ppages">
							{#each items as s (s.href)}
								{@const was = wasName(s.href)}
								<li><a href={to(s.href)}><strong>{s.label}</strong><span>{was || s.about}</span><Icon name="chevronRight" size={15} /></a></li>
							{/each}
						</ul>
					{/if}
				</li>
			{/each}
		</ul>
		<p class="foot">Tower health, drives and jobs live on the <a href={to('/tower')}>Tower page</a>.</p>
	{:else}
		<div class="groups">
			{#each groups as { group, items } (group.id)}
				{@const gs = answer ? groupState(answer, items.map((i) => i.href)) : null}
				<section class="group card" id="group-{group.id}" aria-labelledby="g-{group.id}" data-testid="settings-group">
					<div class="gh">
						<span class="hic" aria-hidden="true"><Icon name={group.icon} size={15} /></span>
						<h2 id="g-{group.id}">{group.label}</h2>
						{#if gs && (gs.state === 'attention' || gs.state === 'unset') && stateWords(gs)}<span class="flag {gs.state === 'attention' ? 'fail' : 'wait'}" data-testid="group-status">{stateWords(gs)}</span>{/if}
					</div>
					<ul>
						{#each items as s (s.href)}
							{@const was = wasName(s.href)}
							<li><a href={to(s.href)} title={s.about}><strong>{s.label}</strong><span>{was || s.about}</span><Icon name="chevronRight" size={15} /></a></li>
						{/each}
					</ul>
				</section>
			{/each}
		</div>
		<p class="foot">Each page says what it replaces, so things you know from Sonarr, Radarr and the others are easy to find. Tower health, drives and jobs live on the <a href={to('/tower')}>Tower page</a>.</p>
	{/if}

	{#if changes}
		<section class="changes card" aria-labelledby="changed-h" data-testid="settings-changes">
			<div class="gh">
				<span class="hic" aria-hidden="true"><Icon name="replay" size={15} /></span>
				<h2 id="changed-h">What changed lately</h2>
				<a class="more" href={to('/settings/changes')}>All changes and Undo</a>
			</div>
			{#if changes.length}
				<ul>
					{#each changes as e (e.ID)}<li><span>{changeLine(e)}</span><time datetime={e.At}>{whenWords(e.At, now)}</time></li>{/each}
				</ul>
			{:else}
				<p class="none">No settings have changed yet.</p>
			{/if}
		</section>
	{/if}
</div>

<style>
	.harbor-settings { display: grid; gap: 18px; padding: 0 0 48px; }
	.card { background: var(--surface-1); border: 1px solid var(--line); border-radius: var(--r-c); }
	.find { display: flex; align-items: center; gap: 12px; max-width: 760px; height: 52px; padding: 0 10px 0 18px; border-radius: var(--r-c); border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text-muted); }
	.find:focus-within { border-color: var(--accent); box-shadow: var(--focus-ring); }
	.find input { flex: 1; min-width: 0; height: 100%; border: 0; background: none; color: var(--text); font: 400 var(--fs-3)/1 var(--font-ui); outline: none; }
	.find input::-webkit-search-cancel-button { display: none; }
	.clear { display: grid; place-items: center; width: 34px; height: 34px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); cursor: pointer; }
	.results { padding: 6px; }
	.results ul, .group ul, .changes ul { margin: 0; padding: 0; list-style: none; }
	.results a { display: flex; align-items: center; gap: 14px; padding: 10px 12px; border-radius: var(--r-b); color: var(--text); text-decoration: none; }
	.results a:hover, .results a:focus-visible { background: var(--surface-2); outline: none; }
	.ico { display: grid; place-items: center; flex: none; width: 28px; height: 28px; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); }
	.words { display: grid; gap: 2px; flex: 1; min-width: 0; }
	.words strong { font: 500 var(--fs-3)/1.25 var(--font-ui); }
	.words span { font: 400 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); }
	.none { margin: 0; padding: 14px; font: 400 var(--fs-3)/1.4 var(--font-ui); color: var(--text-muted); }
	.groups { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; align-items: start; }
	.group { display: grid; gap: 4px; padding: 14px 12px 8px; scroll-margin-top: calc(var(--topbar, 0px) + 16px); }
	.gh { display: flex; align-items: center; gap: 10px; padding: 0 6px 6px; }
	.hic { width: 30px; height: 30px; border-radius: var(--r-b); display: grid; place-items: center; flex: none; background: color-mix(in srgb, var(--accent) 16%, transparent); color: var(--accent-text); }
	.gh h2 { margin: 0; font: 600 var(--fs-3)/1.2 var(--font-ui); color: var(--text); }
	.flag { margin-left: auto; padding: 5px 9px; border-radius: var(--r-b); font: 600 var(--fs-1)/1 var(--font-ui); white-space: nowrap; }
	.flag.fail { background: color-mix(in srgb, var(--fail) 20%, transparent); color: var(--fail-text); }
	.flag.wait { background: color-mix(in srgb, var(--wait) 20%, transparent); color: var(--wait-text); }
	.group li + li { border-top: 1px solid var(--line); }
	.group a { display: grid; grid-template-columns: 1fr auto; align-items: center; gap: 2px 8px; padding: 10px 6px; border-radius: var(--r-b); color: var(--text); text-decoration: none; }
	.group a strong { font: 500 var(--fs-3)/1.25 var(--font-ui); }
	.group a span { grid-column: 1; font: 400 var(--fs-2)/1.3 var(--font-ui); color: var(--text-faint); }
	.group a > :global(.icon) { grid-column: 2; grid-row: 1 / span 2; color: var(--text-faint); }
	.group a:hover, .group a:focus-visible { background: var(--surface-2); outline: none; }
	.foot { margin: 0; font: 400 var(--fs-2)/1.45 var(--font-ui); color: var(--text-muted); }
	.foot a, .more { color: var(--accent-text); }
	.changes { display: grid; gap: 4px; padding: 14px 18px; }
	.more { margin-left: auto; font: 500 var(--fs-2)/1 var(--font-ui); text-decoration: none; white-space: nowrap; }
	.more:hover { text-decoration: underline; }
	.changes li { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 16px; padding: 10px 0; border-top: 1px solid var(--line); font: 400 var(--fs-2)/1.4 var(--font-ui); color: var(--text); }
	.changes time { color: var(--text-muted); font-size: var(--fs-2); white-space: nowrap; }
	.changes .none { padding: 0; }
	/* Phones: one row per group, opening in place (part 6). */
	.pgroups { list-style: none; margin: 0; padding: 0; overflow: hidden; }
	.pgroups > li + li { border-top: 1px solid var(--line); }
	.prow { display: flex; align-items: center; gap: 14px; width: 100%; min-height: 64px; padding: 10px 14px; border: 0; background: transparent; color: var(--text); text-align: start; cursor: pointer; }
	.prow:focus-visible { outline: none; box-shadow: inset var(--focus-ring); }
	.pic { width: 34px; height: 34px; flex: none; display: grid; place-items: center; border-radius: var(--r-b); color: var(--accent); background: color-mix(in srgb, var(--accent) 16%, transparent); }
	.pwords { flex: 1; min-width: 0; display: grid; gap: 3px; }
	.pwords strong { font: 500 var(--fs-3)/1.2 var(--font-ui); }
	.pwords span { font: 400 var(--fs-2)/1.3 var(--font-ui); color: var(--text-muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.pdot { width: 8px; height: 8px; border-radius: 50%; flex: none; }
	.pdot.fail { background: var(--fail); }
	.pdot.wait { background: var(--wait); }
	.pchev { color: var(--text-faint); display: grid; }
	.ppages { list-style: none; margin: 0; padding: 0 14px 8px 62px; }
	.ppages a { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 2px 8px; padding: 10px 0; border-top: 1px solid var(--line); color: var(--text); text-decoration: none; }
	.ppages a strong { font: 500 var(--fs-3)/1.25 var(--font-ui); grid-column: 1; }
	.ppages a span { font: 400 var(--fs-1)/1.3 var(--font-ui); color: var(--text-muted); grid-column: 1; }
	.ppages a :global(.icon) { grid-column: 2; grid-row: 1 / span 2; color: var(--text-faint); }
	@media (max-width: 1100px) { .groups { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
	@media (max-width: 767px) {
		.harbor-settings { padding: 4px 0 96px; }
		.groups { grid-template-columns: 1fr; }
		.find input { font-size: var(--fs-3); }
	}
</style>
