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
	<div class="fd" id="failing" data-testid="tower-failing">
		<div class="fd-h">
			<span class="hic"><Icon name="alert" size={15} /></span>
			<h2>{d.label} may be failing</h2>
			<span class="muted">{d.words}{d.note ? `. ${d.note}` : ''}</span>
		</div>
		<div class="fd-b">
			{#if !d.listed}
				<p class="muted">Tower lists what is on it within the hour.</p>
			{:else}
				<p><b>{d.folders.toLocaleString('en-US')} folders</b> are on it{d.titles.length ? `, ${d.titles.length} of them movies and shows Harbor knows` : ''}.{d.other.length ? ` ${d.other.length} more (music, books and other folders) are listed below.` : ''}</p>
			{/if}
			{#if d.copy}<p class="state {d.copy.state}">{copyWords(d.copy)}</p>{/if}
			<div class="acts">
				<button class="btn" type="button" disabled={busy !== '' || d.copy?.state === 'running'} onclick={() => copy(d)}>{busy === `copy:${d.name}` ? 'Asking…' : 'Copy it to another disk'}</button>
				<button class="btn" type="button" disabled={busy !== '' || !d.titles.length} onclick={() => regetAll(d)}>{busy === `reget:${d.name}` ? 'Asking…' : 'Get them all again'}</button>
			</div>
			<p class="hint muted">Copy first while it still reads. Unraid can rebuild one dead disk from parity; Get them all again is for when it can't.</p>
			{#if d.titles.length || d.other.length}
				<ul>
					{#each showAll[d.name] ? d.titles : d.titles.slice(0, 24) as t (t.id)}
						<li><a href={to(`/library/${t.id}`)}>{t.name}</a></li>
					{/each}
					{#if showAll[d.name]}
						{#each d.other as o (o)}<li class="muted">{o}</li>{/each}
					{/if}
				</ul>
				{#if !showAll[d.name] && (d.titles.length > 24 || d.other.length)}
					<button class="btn sm" type="button" onclick={() => (showAll[d.name] = true)}>Show everything on it</button>
				{/if}
			{/if}
		</div>
	</div>
{/each}

<style>
	.fd { grid-column: 1 / -1; overflow: hidden; border: 1px solid color-mix(in srgb, var(--bad, #e5484d) 45%, var(--line)); border-radius: var(--r-c); background: color-mix(in srgb, var(--bad, #e5484d) 6%, var(--surface-1)); }
	.fd-h { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 14px 18px; border-bottom: 1px solid var(--line); }
	.fd-h h2 { margin: 0; font: 600 var(--fs-3)/1.2 var(--font-display); color: var(--text); }
	.hic { display: grid; place-items: center; width: 26px; height: 26px; border-radius: var(--r-s); background: color-mix(in srgb, var(--bad, #e5484d) 18%, transparent); color: var(--bad, #e5484d); }
	.fd-b { display: grid; gap: 10px; padding: 14px 18px; font: 500 var(--fs-2)/1.45 var(--font-ui); color: var(--text); }
	.fd-b p { margin: 0; }
	.muted { color: var(--text-muted); }
	.hint { font-size: var(--fs-2); }
	.state.done { color: var(--good, var(--accent-text)); }
	.state.failed, .state.no_room { color: var(--bad, #e5484d); }
	.acts { display: flex; flex-wrap: wrap; gap: 8px; }
	.btn { display: inline-flex; align-items: center; height: 36px; padding: 0 14px; border: 1px solid var(--line-strong, var(--line)); border-radius: var(--r-b); background: var(--surface-1); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.btn:disabled { opacity: 0.55; cursor: default; }
	.btn.sm { justify-self: start; height: 30px; font-size: var(--fs-2); }
	ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 4px 14px; margin: 0; padding: 0; list-style: none; font-size: var(--fs-2); }
	li { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	li a { color: var(--text); text-decoration: none; }
	li a:hover { color: var(--accent-text); }
</style>
