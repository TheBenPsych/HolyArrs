<!-- Harbor: switch over, one old app at a time (fixer pick 3). Each app
     shows its checks; the button only works once every one is green and the
     apps before it have moved. The old app is stopped, not deleted, so Put
     it back starts it again. -->
<script lang="ts">
	import { everyWhileVisible } from './while-visible.ts';
	import { onMount } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { switchGroups, type SwitchApp } from './media.ts';

	let { apps = $bindable(null) }: { apps?: SwitchApp[] | null } = $props();
	const g = $derived(switchGroups(apps ?? []));
	let failed = $state('');
	let busy = $state('');
	let asking = $state('');

	async function load(fresh = false) {
		failed = '';
		try {
			apps = (await api.get<{ apps: SwitchApp[] }>(`/harbor/switch${fresh ? '?fresh=1' : ''}`)).apps;
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => {
		void load();
		return everyWhileVisible(20_000, () => {
			if (apps?.some((a) => a.state === 'moving')) void load();
		});
	});

	async function act(app: string, what: 'move' | 'back') {
		busy = app;
		asking = '';
		try {
			const r = await api.post<{ words: string }>(`/harbor/switch/${app}/${what}`, {});
			toasts.push(r.words, 'ok');
			await load();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
	const stateWords: Record<SwitchApp['state'], string> = { old: 'Still the old app', moving: 'Moving…', harbor: 'Angler does it', later: 'Later' };
	const icons: Record<string, IconName> = { radarr: 'film', sonarr: 'tv', lidarr: 'music', prowlarr: 'search', bazarr: 'subtitle', seerr: 'requests' };
	const bad = (a: SwitchApp) => (a.checks ?? []).filter((c) => !c.ok);
	const good = (a: SwitchApp) => (a.checks ?? []).filter((c) => c.ok);
</script>

{#snippet head(a: SwitchApp)}
	<div class="hb-row">
		<span class="hb-sq"><Icon name={a.state === 'harbor' ? 'check' : (icons[a.app] ?? 'archive')} size={21} /></span>
		<div class="g"><b>{a.name} <span>{a.job}</span></b><small class="st">{stateWords[a.state]}{a.line ? `. ${a.line}` : ''}</small></div>
		{#if a.can_back}<button type="button" class="hb-btn" disabled={busy !== ''} onclick={() => void act(a.app, 'back')}>Put {a.name} back</button>{/if}
		{#if a.state === 'old' && a.checks?.length && asking !== a.app && (a === g.next || a.can_move)}<button type="button" class="hb-btn" class:y={a.can_move} disabled={!a.can_move || busy !== ''} onclick={() => (asking = a.app)}>Move to Angler</button>{/if}
	</div>
	{#if asking === a.app}
		<div class="hb-note wait ask">
			<Icon name="alert" size={18} />
			<span>Angler takes over: {a.job.toLowerCase()} goes through Angler, Glowfin follows within 5 minutes, and {a.name} is stopped (not deleted).</span>
			<div class="hb-acts">
				<button type="button" class="hb-btn y" disabled={busy === a.app} onclick={() => void act(a.app, 'move')}>Yes, move it</button>
				<button type="button" class="hb-btn" onclick={() => (asking = '')}>Not now</button>
			</div>
		</div>
	{/if}
{/snippet}

{#snippet todo(a: SwitchApp)}
	{#each bad(a) as c (c.name)}
		<li class={c.must ? 'fail' : 'wait'}><Icon name={c.must ? 'x' : 'alert'} size={16} /><span><b>{c.name}.</b> {c.line} {#if c.link}<a href={to(c.link)}>Open</a>{/if}</span></li>
	{/each}
{/snippet}

{#if failed || !apps}
	<section class="hb-deck" data-testid="harbor-switch-apps"><p class="hb-empty">{failed || 'Loading…'}</p></section>
{:else}
	{#if g.next}
		{@const a = g.next}
		<section class="hb-deck" data-testid="harbor-switch-apps" aria-labelledby="apps-h">
			<div class="hb-dh">
				<h2 id="apps-h">{a.state === 'moving' ? 'Moving now' : 'Next'}</h2>
				<p>An old app is stopped, not deleted, so you can always put it back.</p>
				<span class="sp"></span>
				<button type="button" class="hb-btn q" onclick={() => void load(true)}><Icon name="refresh" size={17} />Check again</button>
			</div>
			<div class="app {a.state}" data-testid="switch-app-{a.app}">
				{@render head(a)}
				{#if a.checks?.length}
					<ul>
						{@render todo(a)}
						{#if good(a).length}
							<li>
								<details>
									<summary><Icon name="check" size={16} />{good(a).length} {good(a).length === 1 ? 'check' : 'checks'} passed</summary>
									{#each good(a) as c (c.name)}<p><b>{c.name}.</b> {c.line}</p>{/each}
								</details>
							</li>
						{/if}
					</ul>
				{/if}
			</div>
		</section>
	{/if}
	{#if g.after.length}
		<section class="hb-deck">
			<div class="hb-dh"><h2>After that</h2></div>
			{#each g.after as a (a.app)}
				<div class="app {a.state}" data-testid="switch-app-{a.app}">
					{@render head(a)}
					{#if bad(a).length}
						<ul><li><details><summary>{bad(a).length} {bad(a).length === 1 ? 'check' : 'checks'} to go</summary><ul class="in">{@render todo(a)}</ul></details></li></ul>
					{/if}
				</div>
			{/each}
		</section>
	{/if}
	{#if g.moved.length}
		<section class="hb-deck">
			<div class="hb-dh"><h2>Moved</h2></div>
			{#each g.moved as a (a.app)}<div class="app {a.state}" data-testid="switch-app-{a.app}">{@render head(a)}</div>{/each}
		</section>
	{/if}
{/if}

<style>
	.app + .app { border-top: 1px solid var(--line); }
	.hb-sq { background: var(--surface-2); color: var(--text-muted); }
	.harbor .hb-sq { background: var(--ok-soft); color: var(--ok-text); }
	.moving .hb-sq { background: var(--wait-soft); color: var(--wait-text); }
	.harbor .st { color: var(--accent-text); }
	.moving .st { color: var(--wait-text); }
	ul { display: grid; gap: 7px; margin: 0; padding: 0 0 16px 65px; list-style: none; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	ul.in { padding: 8px 0 4px; }
	li { display: flex; align-items: flex-start; gap: 9px; }
	li > :global(svg), summary :global(svg) { flex: none; margin-top: 2px; }
	li b { color: var(--text); font-weight: 500; }
	li a { color: var(--accent-text); }
	.fail > :global(svg) { color: var(--fail-text); }
	.wait > :global(svg) { color: var(--wait-text); }
	summary { display: flex; align-items: center; gap: 9px; width: fit-content; min-height: 28px; border-radius: var(--r-s); cursor: pointer; list-style: none; }
	summary::-webkit-details-marker { display: none; }
	summary :global(svg) { margin: 0; color: var(--accent-text); }
	summary:hover { color: var(--text); }
	summary:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	details p { margin: 6px 0 0 25px; }
	.ask { flex-wrap: wrap; margin: 0 0 14px 65px; }
	.ask > span { flex: 1 1 260px; }
	@media (max-width: 767px) {
		.hb-row { flex-wrap: wrap; }
		.hb-row .g { flex-basis: calc(100% - 70px); }
		.hb-row > .hb-btn { flex: 1; margin-inline-start: 65px; }
		ul { padding-inline-start: 0; }
		.ask { margin-inline-start: 0; }
	}
</style>
