<!-- The recycle bin inside History (redesign 4, batch 3, Ben 2026-12-21): what
     Harbor removed or swapped for a better copy, by title, with how long it
     stays. Put it back never writes over a file: when another one is in its
     place, it asks. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { heldFileName as fileName, titleArt, type HeldFile, type RestoreHow, type RestoreResult } from '#lib/mediafiles/index.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import HarborTide from './HarborTide.svelte';
	import { sizeShort } from './activity.ts';
	import { binGroups, goneWords, type BinGroup } from './past.ts';

	let { find = '' }: { find?: string } = $props();

	const owner = $derived(session.can('owner'));
	/** ?title=12: only one title's files (from its own page). */
	const only = $derived(Number(page.url.searchParams.get('title')) || 0);

	let files = $state.raw<HeldFile[]>([]);
	let art = $state.raw(new Map<number, string>());
	let keepDays = $state<number | null>(null);
	let loaded = $state(false);
	let failed = $state('');
	let busy = $state('');
	/** The row that asks before it deletes for good; 'all' for the whole bin. */
	let sure = $state('');
	let open = $state('');
	/** Files whose place is taken, per row: swap or keep both. */
	let taken = $state.raw<{ key: string; ids: number[]; swap: boolean } | null>(null);

	async function load() {
		try {
			files = (await api.get<{ files: HeldFile[] }>('/holding')).files ?? [];
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			loaded = true;
		}
	}
	onMount(() => {
		void load();
		void titleArt().then((m) => (art = m), () => {});
		void api.get<{ holding_days: number }>('/settings/files').then((r) => (keepDays = r.holding_days), () => {});
	});

	const shown = $derived.by(() => {
		const q = find.trim().toLowerCase();
		return files.filter((f) => (!only || f.title_id === only) && (!q || `${f.title} ${fileName(f.path)}`.toLowerCase().includes(q)));
	});
	const groups = $derived(binGroups(shown));
	const size = $derived(shown.reduce((n, f) => n + f.size, 0));
	const count = (n: number) => `${n} ${n === 1 ? 'file' : 'files'}`;

	async function putBack(key: string, ids: number[], how: RestoreHow) {
		busy = key;
		taken = null;
		try {
			const r = await api.post<{ results: RestoreResult[] }>('/holding/restore', { ids, how });
			const ok = r.results.filter((x) => x.result === 'restored').length;
			const blocked = r.results.filter((x) => x.taken);
			const bad = r.results.find((x) => x.result !== 'restored' && !x.taken);
			if (ok) toasts.push(how === 'swap' ? (ok === 1 ? 'The old copy is back.' : `${count(ok)} are back.`) : `Put ${count(ok)} back.`, 'ok');
			if (bad) toasts.push(`Could not put ${fileName(bad.path ?? '') || 'a file'} back.`, 'fail', { body: bad.result });
			if (blocked.length) taken = { key, ids: blocked.map((x) => x.id), swap: blocked.every((x) => x.can_swap) };
			await load();
		} catch (e) {
			toasts.push('Could not put it back.', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}
	async function deleteNow(key: string, ids: number[]) {
		busy = key;
		try {
			const r = await api.post<{ results: RestoreResult[] }>('/holding/delete', { ids });
			const n = r.results.filter((x) => x.result === 'deleted').length;
			const bad = r.results.find((x) => x.result !== 'deleted' && x.result !== 'not in a holding folder');
			if (n) toasts.push(`Deleted ${count(n)} for good.`, 'ok');
			if (bad) toasts.push('Some files could not be deleted.', 'fail', { body: bad.result });
			sure = '';
			await load();
		} catch (e) {
			toasts.push('Could not delete.', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}
	const what = (g: BinGroup<HeldFile>) => `${count(g.files.length)}${g.replaced ? (g.files.length === 1 ? ', an old copy' : ', old copies') : ', removed'}, ${sizeShort(g.size)}`;
</script>

<div class="bin" data-testid="harbor-bin">
	{#if failed && !files.length}
		<div class="hb-empty"><b>Angler could not read the recycle bin</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
	{:else if !loaded}
		<div class="hb-empty">Reading…</div>
	{:else if !groups.length}
		<div class="hb-empty"><b>{find.trim() || only ? 'Nothing here for that' : 'The recycle bin is empty'}</b>{#if only}<a href={to('/downloads/history?only=bin')}>Show the whole bin</a>{:else}Files you remove, and old copies Angler swapped for better ones, wait here before they go for good.{/if}</div>
	{:else}
		<div class="top">
			<p>{count(shown.length)}, {sizeShort(size)}. {keepDays ? `Each one stays ${keepDays} ${keepDays === 1 ? 'day' : 'days'}, then it is gone for good.` : keepDays === 0 ? 'They stay until you empty the bin.' : ''} {#if session.can('settings')}<a href={to('/settings/naming#holding-days')}>Change how long</a>{/if}{#if only}{' '}<a href={to('/downloads/history?only=bin')}>Show the whole bin</a>{/if}</p>
			{#if owner && sure !== 'all'}<button type="button" class="hb-btn q" onclick={() => (sure = 'all')}>{only || find.trim() ? 'Delete these now' : 'Empty the bin'}</button>{/if}
		</div>
		{#if sure === 'all'}{@render ask('all', shown.map((f) => f.id))}{/if}
		<div class="hb-deck">
			{#each groups as g (g.key)}
				{@const ids = g.files.map((f) => f.id)}
				<div class="hb-row ask">
					<span class="c"><HarborTide src={art.get(g.titleId)} name={g.name} width={44} dim /></span>
					<div class="g">
						<b>{#if g.titleGone || !g.titleId}{g.name}{:else}<a href={to(`/library/${g.titleId}`)}>{g.name}</a>{/if}</b>
						<small>{what(g)}</small>
						<small>{goneWords(g.expires)}</small>
					</div>
					<div class="hb-acts">
						<button type="button" class="hb-btn q" aria-expanded={open === g.key} onclick={() => (open = open === g.key ? '' : g.key)}>{open === g.key ? 'Hide' : 'Files'}</button>
						{#if owner}<button type="button" class="hb-btn q" onclick={() => (sure = sure === g.key ? '' : g.key)}>Delete</button>{/if}
						<button type="button" class="hb-btn" disabled={busy === g.key} onclick={() => void putBack(g.key, ids, g.replaced ? 'swap' : '')}><Icon name="replay" size={16} />{busy === g.key ? 'Working…' : ids.length > 1 ? 'Put them back' : 'Put it back'}</button>
					</div>
				</div>
				{#if sure === g.key}{@render ask(g.key, ids)}{/if}
				{#if taken?.key === g.key}
					{@const t = taken}
					<div class="q" role="alert">
						<p><b>Another file is in {t.ids.length > 1 ? 'the place of some of them' : 'its place'} now.</b> {t.swap ? 'Swap them, and the one there goes to the bin. Or keep both.' : 'You can keep both.'}</p>
						<div class="hb-acts"><button type="button" class="hb-btn q" onclick={() => (taken = null)}>Leave it</button><button type="button" class="hb-btn" onclick={() => void putBack(g.key, t.ids, 'both')}>Keep both</button>{#if t.swap}<button type="button" class="hb-btn y" onclick={() => void putBack(g.key, t.ids, 'swap')}>Swap them</button>{/if}</div>
					</div>
				{/if}
				{#if open === g.key}
					<ul class="all">
						{#each g.files as f (f.id)}<li><span title={f.path}>{fileName(f.path)}</span><small>{sizeShort(f.size)}</small>{#if g.files.length > 1}<button type="button" class="hb-btn q" onclick={() => void putBack(g.key, [f.id], g.replaced ? 'swap' : '')}>Put back</button>{/if}</li>{/each}
					</ul>
				{/if}
			{/each}
		</div>
	{/if}
</div>

{#snippet ask(key: string, ids: number[])}
	<div class="q" role="alert" data-testid="harbor-bin-sure">
		<p><b>Delete {count(ids.length)} for good?</b> This cannot be undone.</p>
		<div class="hb-acts"><button type="button" class="hb-btn" onclick={() => (sure = '')}>Keep {ids.length === 1 ? 'it' : 'them'}</button><button type="button" class="hb-btn bad" disabled={busy === key} onclick={() => void deleteNow(key, ids)}>Delete for good</button></div>
	</div>
{/snippet}

<style>
	.bin { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; font-family: var(--font-ui); }
	.top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 6px 20px; }
	p { margin: 0; max-width: 76ch; color: var(--text-muted); font: 400 var(--fs-3)/1.5 var(--font-ui); }
	p b { color: var(--text); font-weight: 500; }
	p a, .hb-empty a { color: var(--accent-text); }
	.hb-deck { padding-block: 6px; }
	.hb-row .c { width: 44px; cursor: default; }
	.q[role] { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 20px; margin: 0 0 12px; padding: 12px 16px; border-radius: var(--r-b); background: var(--surface-2); }
	.q[role] .hb-btn:not(.y, .bad) { background: var(--surface-3); }
	.hb-btn.bad { background: var(--fail-soft); color: var(--fail-text); }
	.all { margin: 0 0 12px 59px; padding: 0; list-style: none; border-radius: var(--r-b); background: var(--surface-2); }
	.all li { display: flex; align-items: center; gap: 14px; min-height: 40px; padding: 6px 14px; color: var(--text); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.all li + li { border-top: 1px solid var(--line); }
	.all span { flex: 1; min-width: 0; overflow-wrap: anywhere; }
	.all small { flex: none; color: var(--text-muted); font: inherit; }
	@media (max-width: 767px) {
		.all { margin-inline-start: 0; }
		.hb-row.ask .hb-acts { padding-inline-start: 0; }
		.top .hb-btn.q { margin-inline-start: -15px; }
	}
</style>
