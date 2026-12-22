<!-- Harbor: the sites Harbor asks for manga (redrawn in redesign 4, batch 5). It lists the manga sites the
     owner switched on in the engine and lets them say which ones Harbor
     asks, in what order, whether official sites lead, and English only.
     Harbor adds no sites itself; that is done in the engine's own page. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api as client, message } from '#lib/core/api.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import { sitesLine, type MangaSites, type MangaSiteRules } from './manga.ts';

	let { engine }: { engine: string } = $props();
	let view = $state<MangaSites | null>(null);
	let error = $state('');
	let saving = $state(false);

	onMount(() => {
		client.get<MangaSites>('/harbor/manga/sites').then((v) => (view = v), (e) => (error = message(e)));
	});
	async function save(rules: MangaSiteRules) {
		if (!view || saving) return;
		saving = true;
		error = '';
		try {
			view = await client.put<MangaSites>('/harbor/manga/sites', rules);
		} catch (e) {
			error = message(e);
		} finally {
			saving = false;
		}
	}
	const rules = $derived(view?.rules ?? { english_only: true, official: 'first' as const, off: [], order: [] });
	function toggle(id: string) {
		const off = rules.off.includes(id) ? rules.off.filter((x) => x !== id) : [...rules.off, id];
		void save({ ...rules, off });
	}
	function move(id: string, by: number) {
		if (!view) return;
		const ids = view.sites.map((s) => s.id);
		const at = ids.indexOf(id);
		const to = at + by;
		if (at < 0 || to < 0 || to >= ids.length) return;
		[ids[at], ids[to]] = [ids[to], ids[at]];
		void save({ ...rules, order: ids });
	}
	const official = [
		{ id: 'first', label: 'Official first', why: 'Official sites lead. Fan sites only fill the gaps.' },
		{ id: 'only', label: 'Official only', why: 'Nothing from fan sites, even if chapters are missing.' },
		{ id: 'any', label: 'My order', why: 'Only the order below decides.' }
	] as const;
</script>

<section class="sites" data-testid="harbor-manga-sites">
	<h2 class="hb-sect">Sites Harbor asks{#if view}<small>{sitesLine(view)}</small>{/if}</h2>
	{#if error}<p class="hb-note bad"><Icon name="alert" size={18} /><span>Harbor could not read the sites: {error}</span></p>{/if}
	{#if view}
		<div class="hb-deck">
			<div class="set">
				<span class="g"><b>Official releases</b><small>{official.find((o) => o.id === rules.official)?.why}</small></span>
				<div class="hb-seg" role="group" aria-label="Official releases">
					{#each official as o (o.id)}<button type="button" aria-pressed={rules.official === o.id} disabled={saving} onclick={() => save({ ...rules, official: o.id })}>{o.label}</button>{/each}
				</div>
			</div>
			<div class="set">
				<span class="g"><b>English only</b><small>{rules.english_only ? 'Sites in another language are never asked.' : 'Sites in every language are asked.'}</small></span>
				<button type="button" class="onoff" role="switch" aria-checked={rules.english_only} aria-label="English only" disabled={saving} onclick={() => save({ ...rules, english_only: !rules.english_only })}><i></i></button>
			</div>
		</div>
		{#if view.sites.length}
			<p class="hush">When two sites have the same chapter, the one higher up is used.</p>
			<ol class="hb-deck">
				{#each view.sites as s, i (s.id)}
					<li class="hb-row" class:idle={!s.asked}>
						<span class="place">{i + 1}</span>
						<span class="g"><b>{s.name}</b><small>{s.asked ? [s.official ? 'Official' : '', s.lang.toLowerCase().startsWith('en') ? 'English' : s.lang.toUpperCase()].filter(Boolean).join(', ') : s.why}</small></span>
						<button type="button" class="hb-ib" onclick={() => move(s.id, -1)} disabled={saving || i === 0} aria-label="Move {s.name} up"><Icon name="chevronUp" size={18} /></button>
						<button type="button" class="hb-ib" onclick={() => move(s.id, 1)} disabled={saving || i === view.sites.length - 1} aria-label="Move {s.name} down"><Icon name="chevronDown" size={18} /></button>
						<button type="button" class="onoff" role="switch" aria-checked={!s.off} aria-label="Ask {s.name}" onclick={() => toggle(s.id)} disabled={saving}><i></i></button>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="hush">No manga sites are switched on in the engine yet.</p>
		{/if}
		<p class="hush">To add or remove a site itself, open <a href={engine} target="_blank" rel="noreferrer">the engine's own page</a>, then Settings, Browse, Extensions.</p>
	{:else if !error}
		<p class="hush" aria-busy="true">Reading the sites…</p>
	{/if}
</section>

<style>
	.sites { min-width: 0; }
	.hb-sect { margin-top: 12px; }
	.set { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 24px; min-height: 64px; }
	.set + .set { margin-top: 6px; padding-top: 6px; border-top: 1px solid var(--line); }
	.set .g { flex: 1 1 220px; min-width: 0; }
	.set b { font: 500 var(--fs-3)/1.3 var(--font-ui); }
	.set small { display: block; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	ol { margin: 0; padding-block: 6px; list-style: none; }
	li .place { width: 22px; flex: none; color: var(--text-muted); font: 400 var(--fs-3)/1 var(--font-ui); text-align: center; font-variant-numeric: tabular-nums; }
	li .hb-ib { width: 38px; margin-inline-end: -10px; }
	li .hb-ib:disabled { opacity: 0.3; }
	li.idle :is(b, .place) { color: var(--text-muted); }
	.onoff { flex: none; display: grid; place-items: center; width: 52px; height: 44px; padding: 0; border: 0; border-radius: var(--r-b); background: none; cursor: pointer; }
	.onoff i { width: 40px; height: 23px; padding: 3px; border-radius: var(--r-pill); background: var(--surface-3); box-shadow: inset 0 0 0 1px var(--text-muted); }
	.onoff i::after { content: ''; display: block; width: 17px; height: 17px; border-radius: 50%; background: var(--text-muted); transition: transform var(--speed-in); }
	.onoff[aria-checked='true'] i { background: var(--accent); box-shadow: none; }
	.onoff[aria-checked='true'] i::after { transform: translateX(17px); background: var(--surface-1); }
	.onoff:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hush { margin: 16px 0 10px; color: var(--text-muted); font: 400 var(--fs-3)/1.5 var(--font-ui); }
	.hush a { color: var(--accent-text); }
	@media (max-width: 767px) { .set .hb-seg { width: 100%; } .hb-row { gap: 8px; } }
</style>
