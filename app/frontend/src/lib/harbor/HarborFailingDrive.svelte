<!-- Harbor Tower page: what is on a failing drive (redesign 3, picked later).
     Shows only when a data disk has errors or a bad status. Tower lists the
     folders on it once an hour; Harbor names its titles. Copy it to another
     disk asks Tower to copy (never delete) the disk's media to the healthy
     disk with the most room; Get them all again asks Harbor to look for each
     title, for when the disk dies and can't be rebuilt. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';

	type Disk = {
		name: string;
		label: string;
		words: string;
		note?: string;
		listed: boolean;
		folders: number;
		titles: { id: number; name: string; kind: string }[];
		other: string[];
		copy?: { disk: string; to: string; state: string; t: number };
	};
	let disks = $state<Disk[]>([]);
	let busy = $state('');
	let showAll = $state<Record<string, boolean>>({});

	async function load() {
		disks = (await api.get<{ disks: Disk[] }>('/harbor/tower/failing').catch(() => ({ disks }))).disks ?? [];
	}
	onMount(() => {
		void load();
		const t = setInterval(() => document.visibilityState === 'visible' && void load(), 60_000);
		return () => clearInterval(t);
	});

	const copyWords = (c: Disk['copy']) => {
		if (!c) return '';
		const dest = `disk ${c.to.replace(/^disk/, '')}`;
		switch (c.state) {
			case 'running': return `Copying to ${dest} now. Nothing is deleted.`;
			case 'done': return `Copied to ${dest}. Replace the drive when you can.`;
			case 'no_room': return 'No healthy disk has room for all of it. Free some space, then try again.';
			default: return `The copy to ${dest} stopped part way. Try again; files already copied are skipped.`;
		}
	};

	async function copy(d: Disk) {
		busy = `copy:${d.name}`;
		try {
			const r = await api.post<{ message: string }>(`/harbor/tower/failing/${d.name}/copy`, {});
			toasts.push(r.message, 'info');
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
	async function regetAll(d: Disk) {
		busy = `reget:${d.name}`;
		let bad = 0;
		for (const t of d.titles) await api.post(`/titles/${t.id}/search`, {}).catch(() => bad++);
		busy = '';
		toasts.push(bad ? `Harbor is looking for ${d.titles.length - bad} of ${d.titles.length}. ${bad} could not start.` : `Harbor is looking for all ${d.titles.length}. Anything missing comes back by itself.`, bad ? 'fail' : 'info');
	}
</script>

{#each disks as d (d.name)}
	<section class="hb-deck fd" id="failing" data-testid="tower-failing">
		<div class="hb-dh"><Icon name="alert" size={20} /><h2>{d.label} may be failing</h2><p>{d.words}{d.note ? `. ${d.note}` : ''}</p></div>
		{#if !d.listed}
			<p>Tower lists what is on it within the hour.</p>
		{:else}
			<p>{d.folders.toLocaleString('en-US')} {d.folders === 1 ? 'folder is' : 'folders are'} on it{d.titles.length ? `, ${d.titles.length} of them movies and shows Harbor knows` : ''}.{d.other.length ? ` ${d.other.length} more are music, books and other folders.` : ''}</p>
		{/if}
		{#if d.copy}<p class="state {d.copy.state}">{copyWords(d.copy)}</p>{/if}
		<p class="hint">Copy first while it still reads. Unraid can rebuild one dead drive from parity; "Get them all again" is for when it can't.</p>
		<div class="acts">
			<button class="hb-btn y" type="button" disabled={busy !== '' || d.copy?.state === 'running'} onclick={() => copy(d)}>{busy === `copy:${d.name}` ? 'Asking…' : 'Copy it to another drive'}</button>
			<button class="hb-btn" type="button" disabled={busy !== '' || !d.titles.length} onclick={() => regetAll(d)}>{busy === `reget:${d.name}` ? 'Asking…' : 'Get them all again'}</button>
		</div>
		{#if d.titles.length || d.other.length}
			<ul>
				{#each showAll[d.name] ? d.titles : d.titles.slice(0, 24) as t (t.id)}<li><a href={to(`/library/${t.id}`)}>{t.name}</a></li>{/each}
				{#if showAll[d.name]}{#each d.other as o (o)}<li class="hint">{o}</li>{/each}{/if}
			</ul>
			{#if !showAll[d.name] && (d.titles.length > 24 || d.other.length)}<button class="hb-btn q more" type="button" onclick={() => (showAll[d.name] = true)}>Show everything on it</button>{/if}
		{/if}
	</section>
{/each}

<style>
	.fd { background: var(--fail-soft); font: 400 var(--fs-3)/1.45 var(--font-ui); }
	.fd .hb-dh { justify-content: flex-start; margin-bottom: 4px; }
	.fd .hb-dh :global(svg) { color: var(--fail); }
	.fd p { max-width: 80ch; margin: 0 0 8px; }
	.fd .hb-dh p, .hint { color: var(--text-muted); font-size: var(--fs-2); }
	.state.done { color: var(--accent-text); }
	.state:is(.failed, .no_room) { color: var(--fail-text); }
	.acts { display: flex; flex-wrap: wrap; gap: 8px; margin: 14px 0; }
	ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 6px 16px; margin: 0; padding: 0; list-style: none; font-size: var(--fs-2); }
	li { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	li a { color: var(--text); text-decoration: none; }
	li a:hover { text-decoration: underline; text-underline-offset: 3px; }
	.more { margin: 6px 0 0 -15px; }
</style>
