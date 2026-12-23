<!-- Harbor: Drop folders (Ben 2026-11-30; redrawn in redesign 4, batch 6).
     One for every kind: Music, Books, Manga and Movies and shows. Put files in
     and Harbor names and files them; anything it can't work out waits here
     with a question. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import './harbor-tower.css';
	import HarborBringTabs from './HarborBringTabs.svelte';
	import HarborTitle from './HarborTitle.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { DropCard } from './media.ts';

	let drops = $state<DropCard[] | null>(null);
	let failed = $state('');
	let answers = $state<Record<string, string>>({});
	let busy = $state('');

	const ICON = { music: 'music', books: 'library', manga: 'image', video: 'film' } as const;
	const ASK = { music: 'Artist - Song', books: 'Author - Book name', manga: 'Manga title', video: '' } as const;

	const asking = $derived((drops ?? []).reduce((n, d) => n + d.needs.length, 0));
	const title = $derived(!asking ? 'Bring in files' : asking === 1 ? 'One file needs a name from you' : `${asking} files need a name from you`);

	async function load() {
		failed = '';
		try {
			drops = (await api.get<{ drops: DropCard[] }>('/harbor/drops')).drops;
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	async function tell(kind: DropCard['kind'], file: string) {
		const said = (answers[kind + file] ?? '').trim();
		if (!said) return;
		busy = kind + file;
		const [a, b] = said.includes(' - ') ? said.split(' - ', 2) : ['', said];
		const body = kind === 'manga' ? { kind, file, title: said } : kind === 'music' ? { kind, file, artist: a.trim(), title: b.trim() } : { kind, file, author: a.trim(), title: b.trim() };
		try {
			drops = (await api.post<{ drops: DropCard[] }>('/harbor/drops/tell', body)).drops;
			toasts.push('Filed.', 'ok');
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
</script>

<section class="tw" aria-label="Drop folders" data-testid="harbor-drops">
	<HarborTitle {title} sub="Put files in a Drop folder on Tower and Angler names them and puts them where they belong.">
		{#snippet actions()}<button type="button" class="hb-btn" onclick={() => void load()}><Icon name="refresh" size={17} />Look again</button>{/snippet}
	</HarborTitle>
	<HarborBringTabs on="drops" />

	{#if failed}
		<div class="hb-empty"><b>Angler could not look in the Drop folders</b>{failed}</div>
	{:else if !drops}
		<p class="hb-empty" aria-busy="true">Looking in the Drop folders…</p>
	{:else}
		<div class="hb-deck">
			{#each drops as d (d.kind)}
				<article data-testid="drop-{d.kind}">
					<span class="hb-sq" class:calm={!d.needs.length}><Icon name={ICON[d.kind]} size={20} /></span>
					<div class="g">
						<h2>{d.name}</h2>
						<p>{d.folder ? `Folder Media/${d.folder}. ` : ''}{d.note ?? ''}</p>
						{#if d.error}<p class="bad">{d.error}</p>
						{:else if d.waiting}<p class="here">{d.waiting} {d.waiting === 1 ? 'file is' : 'files are'} being sorted now.</p>
						{:else if !d.needs.length && !d.sorted.length}<p>Empty right now.</p>{/if}
						{#each d.needs as f (f)}
							<form onsubmit={(e) => (e.preventDefault(), void tell(d.kind, f))}>
								<p><b>{f}</b>Angler could not work this one out. What is it?</p>
								{#if ASK[d.kind]}
									<input placeholder={ASK[d.kind]} aria-label="What is {f}?" bind:value={answers[d.kind + f]} />
									<button type="submit" class="hb-btn y" disabled={busy === d.kind + f || !(answers[d.kind + f] ?? '').trim()}>File it</button>
								{/if}
							</form>
						{/each}
						{#if d.sorted.length}<ul>{#each d.sorted.slice(0, 6) as s, i (i)}<li>{s.text}</li>{/each}</ul>{/if}
					</div>
				</article>
			{/each}
		</div>
	{/if}
</section>

<style>
	article { display: flex; align-items: flex-start; gap: 16px; padding: 20px 0; }
	article:first-child { padding-top: 4px; }
	article:last-child { padding-bottom: 4px; }
	article + article { border-top: 1px solid var(--line); }
	.hb-sq.calm { background: var(--ok-soft); color: var(--ok-text); }
	.g { flex: 1; min-width: 0; }
	h2 { margin: 0; font: 500 var(--fs-4)/1.3 var(--font-ui); }
	.g p { margin: 3px 0 0; max-width: 76ch; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); overflow-wrap: anywhere; }
	.g .bad { color: var(--fail-text); }
	.g .here { color: var(--accent-text); }
	form { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; margin-top: 12px; padding: 14px 16px; border-radius: var(--r-b); background: var(--wait-soft); }
	form p { flex: 1 1 100%; max-width: none; margin: 0; color: var(--text); }
	form b { display: block; font: 500 var(--fs-3)/1.4 var(--font-ui); }
	form input { flex: 1 1 220px; min-width: 0; height: 42px; padding: 0 14px; border: 0; border-radius: var(--r-b); background: var(--surface-1); color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); }
	form input:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	ul { display: grid; gap: 5px; margin: 10px 0 0; padding: 0; list-style: none; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	@media (max-width: 767px) { form .hb-btn { flex: 1 1 100%; } }
</style>
