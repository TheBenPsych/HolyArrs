<!-- Harbor: switch over, one old app at a time (fixer pick 3). Each app
     shows its checks; the button only works once every one is green and the
     apps before it have moved. The old app is stopped, not deleted, so Put
     it back starts it again. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { SwitchApp } from './media.ts';

	let apps = $state<SwitchApp[] | null>(null);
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
		const t = setInterval(() => {
			if (apps?.some((a) => a.state === 'moving')) void load();
		}, 20_000);
		return () => clearInterval(t);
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
	const stateWords: Record<SwitchApp['state'], string> = { old: 'Old app does it', moving: 'Moving…', harbor: 'Harbor does it', later: 'Later' };
</script>

<section class="hm-card hs" data-testid="harbor-switch-apps">
	<div class="hm-card-h">
		<h2>Switch over, one app at a time</h2>
		<button type="button" class="hm-btn hm-small" onclick={() => void load(true)}><Icon name="refresh" size={14} />Check again</button>
	</div>
	<div class="hs-in">
		<p class="hm-note">Radarr first, then Sonarr, then the rest. Each old app is stopped, not deleted, so Put it back starts it again.</p>
		{#if failed}
			<p class="hm-empty">{failed}</p>
		{:else if !apps}
			<p class="hm-note">Loading…</p>
		{:else}
			{#each apps as a (a.app)}
				<div class="hs-app {a.state}" data-testid="switch-app-{a.app}">
					<div class="hs-h">
						<b>{a.name}</b><span class="hm-sub">{a.job}</span>
						<span class="hs-st">{stateWords[a.state]}</span>
					</div>
					{#if a.line}<span class="hm-ln">{a.line}</span>{/if}
					{#if a.checks?.length}
						<ul class="hs-checks">
							{#each a.checks as c (c.name)}
								<li class:bad={!c.ok} class:warn={!c.ok && !c.must}>
									<Icon name={c.ok ? 'check' : c.must ? 'x' : 'alert'} size={14} />
									<span><b>{c.name}.</b> {c.line} {#if !c.ok && c.link}<a class="hm-link" href={to(c.link)}>Open</a>{/if}</span>
								</li>
							{/each}
						</ul>
					{/if}
					{#if a.state === 'old' && a.checks?.length}
						{#if asking === a.app}
							<p class="hm-al">
								<span class="hm-ai"><Icon name="alert" size={18} /></span>
								<span>Harbor takes over: {a.job.toLowerCase()} goes through Harbor, Glowfin follows within 5 minutes, and {a.name} is stopped (not deleted).</span>
							</p>
							<div class="hs-btns">
								<button type="button" class="hm-btn" disabled={busy === a.app} onclick={() => void act(a.app, 'move')}>Yes, move it</button>
								<button type="button" class="hm-btn ghost" onclick={() => (asking = '')}>Not now</button>
							</div>
						{:else}
							<div class="hs-btns"><button type="button" class="hm-btn" disabled={!a.can_move || busy !== ''} onclick={() => (asking = a.app)}>Move to Harbor</button></div>
						{/if}
					{/if}
					{#if a.can_back}
						<div class="hs-btns"><button type="button" class="hm-btn ghost" disabled={busy !== ''} onclick={() => void act(a.app, 'back')}>Put {a.name} back</button></div>
					{/if}
				</div>
			{/each}
		{/if}
	</div>
</section>

<style>
	.hs-in { padding: 14px 18px; display: flex; flex-direction: column; gap: 12px; }
	.hs-app { display: flex; flex-direction: column; gap: 8px; padding: 12px 14px; border: 1px solid var(--line); border-radius: var(--r-c); }
	.hs-app.harbor { border-color: color-mix(in srgb, var(--ok) 45%, transparent); }
	.hs-app.moving { border-color: color-mix(in srgb, var(--wait) 45%, transparent); }
	.hs-app.later { opacity: 0.8; }
	.hs-h { display: flex; align-items: baseline; gap: 10px; flex-wrap: wrap; }
	.hs-st { margin-inline-start: auto; font-size: var(--fs-1); font-weight: 600; color: var(--text-muted); }
	.harbor .hs-st { color: var(--ok); }
	.moving .hs-st { color: var(--wait); }
	.hs-checks { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 5px; font-size: var(--fs-2); }
	.hs-checks li { display: flex; gap: 7px; align-items: flex-start; color: var(--text-muted); }
	.hs-checks li :global(svg) { flex: none; margin-top: 2px; color: var(--ok); }
	.hs-checks li.bad :global(svg) { color: var(--fail); }
	.hs-checks li.warn :global(svg) { color: var(--wait); }
	.hs-checks b { color: var(--text); font-weight: 500; }
	.hs-btns { display: flex; gap: 8px; flex-wrap: wrap; }
</style>
