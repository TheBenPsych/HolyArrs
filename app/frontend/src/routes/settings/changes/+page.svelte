<!-- Harbor's "What changed" page (redesign 3, part 5; Ben said yes on 30 Nov
     2026): every settings change with who, when, and the old and new values,
     with Undo on the newest change of each page. Below it, save every Harbor
     setting as one file and put it back after a reinstall. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { EventPage, EventRecord } from '#lib/core/types.ts';
	import type { PickRulesDetail } from '#lib/downloads/index.ts';
	import { CHANGE_KINDS, changeLine, whenWords, FILE_PAGES, changeViews, keyWords, readSettingsFile, settingsFileName, type SettingsFile } from '#lib/harbor/index.ts';

	let events = $state<EventRecord[] | null>(null);
	let failed = $state('');
	let busy = $state(0);
	const canEdit = $derived(session.can('settings'));
	const now = Date.now();

	async function load() {
		try {
			events = (await api.get<EventPage>(`/events?kind=${CHANGE_KINDS}&limit=60`)).events ?? [];
			failed = '';
		} catch (e) {
			failed = message(e);
			events ??= [];
		}
	}
	onMount(() => void load());

	const rows = $derived(changeViews(events ?? []));
	const byId = $derived(new Map((events ?? []).map((e) => [e.ID, e])));

	// A quality rule puts back its name, kinds and rules; a settings page puts back what it held.
	function undoBody(path: string, before: Record<string, unknown>): unknown {
		if (path.startsWith('/pick-rules/')) return { name: before.name, kinds: before.kinds, body: before.body };
		return before;
	}
	async function undo(id: number, path: string, before: Record<string, unknown>) {
		busy = id;
		try {
			await api.put(path, undoBody(path, before));
			toasts.push('Put back the way it was', 'ok');
			await load();
		} catch (e) {
			toasts.push('Could not undo that', 'fail', { body: message(e) });
		} finally {
			busy = 0;
		}
	}

	// ----- All settings as one file -----
	let saving = $state(false);
	async function saveFile() {
		saving = true;
		try {
			const pages: Record<string, unknown> = {};
			await Promise.all(
				FILE_PAGES.map(async (p) => {
					const v = await api.get<unknown>(p).catch(() => undefined);
					if (v !== undefined) pages[p] = v;
				})
			);
			const list = (await api.get<{ pick_rules: { id: number }[] }>('/pick-rules').catch(() => ({ pick_rules: [] }))).pick_rules ?? [];
			const rules = await Promise.all(list.map((r) => api.get<PickRulesDetail>(`/pick-rules/${r.id}`).catch(() => null)));
			const file: SettingsFile = {
				harbor_settings: 1,
				saved_at: new Date().toISOString(),
				pages,
				quality_rules: rules.filter((r): r is PickRulesDetail => !!r && !r.preset).map((r) => ({ name: r.name, body: { name: r.name, kinds: r.kinds, body: r.body } }))
			};
			const blob = new Blob([JSON.stringify(file, null, 1)], { type: 'application/json' });
			const a = document.createElement('a');
			a.href = URL.createObjectURL(blob);
			a.download = settingsFileName(new Date());
			a.click();
			setTimeout(() => URL.revokeObjectURL(a.href), 4000);
			toasts.push(`Saved ${Object.keys(pages).length} settings pages and ${file.quality_rules.length} quality rules`, 'ok');
		} catch (e) {
			toasts.push('The settings file was not made', 'fail', { body: message(e) });
		} finally {
			saving = false;
		}
	}

	let fileInput = $state<HTMLInputElement>();
	let loaded = $state<SettingsFile | null>(null);
	let loadedName = $state('');
	let putting = $state(false);
	async function pickFile(e: Event) {
		const f = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!f) return;
		const v = readSettingsFile(await f.text());
		if (!v) {
			toasts.push('That is not a Harbor settings file', 'fail');
			return;
		}
		loaded = v;
		loadedName = f.name;
	}
	async function putBack() {
		if (!loaded) return;
		putting = true;
		let ok = 0;
		const missed: string[] = [];
		for (const [p, body] of Object.entries(loaded.pages)) {
			if (!(FILE_PAGES as readonly string[]).includes(p)) continue;
			try {
				await api.put(p, body);
				ok++;
			} catch {
				missed.push(p.split('/').pop() ?? p);
			}
		}
		const have = (await api.get<{ pick_rules: { id: number; name: string }[] }>('/pick-rules').catch(() => ({ pick_rules: [] }))).pick_rules ?? [];
		for (const r of loaded.quality_rules) {
			const same = have.find((h) => h.name === r.name);
			try {
				if (same) await api.put(`/pick-rules/${same.id}`, r.body);
				else await api.post('/pick-rules', r.body);
				ok++;
			} catch {
				missed.push(r.name);
			}
		}
		putting = false;
		loaded = null;
		toasts.push(`Put back ${ok} ${ok === 1 ? 'thing' : 'things'}`, missed.length ? 'info' : 'ok', missed.length ? { body: `Not put back: ${missed.join(', ')}` } : undefined);
		await load();
	}
</script>

<svelte:head><title>What changed · HolyArrs</title></svelte:head>

<div class="chg" data-testid="settings-changes-page">
	<header class="ph">
		<h1>What changed</h1>
		<p class="muted">Every settings change: who, when, and the old and new values. Undo puts a page back the way it was.</p>
	</header>

	<section class="card" aria-label="Settings changes">
		{#if events == null}
			<p class="empty muted">Reading the changes…</p>
		{:else if failed && !rows.length}
			<p class="empty muted">Could not read the changes: {failed}</p>
		{:else if !rows.length}
			<p class="empty muted">No settings have changed yet.</p>
		{:else}
			{#each rows as c (c.id)}
				{@const e = byId.get(c.id)}
				<div class="row" data-testid="change-row">
					<div class="grow">
						<div class="what"><b>{e ? changeLine(e) : ''}</b><time class="muted" datetime={c.at}>{whenWords(c.at, now)}</time></div>
						{#if c.changes.length}
							<ul class="vals">
								{#each c.changes as v (v.key)}<li><span class="k">{keyWords(v.key)}</span> <span class="old">{v.old}</span> <Icon name="arrow" size={12} /> <span class="new">{v.new}</span></li>{/each}
							</ul>
						{/if}
					</div>
					{#if canEdit && c.undo && c.before}
						<button type="button" class="btn sm" disabled={busy === c.id} onclick={() => c.before && undo(c.id, c.path, c.before)}>{busy === c.id ? 'Undoing…' : 'Undo'}</button>
					{:else if c.path && !c.before && c.changes.length}
						<a class="btn sm ghost" href={to(c.path.startsWith('/pick-rules/') ? '/settings' + c.path : c.path)} title="This page holds a key or password, so it is changed back on its own page">Open</a>
					{/if}
				</div>
			{/each}
		{/if}
	</section>

	{#if canEdit}
		<section class="card file" aria-labelledby="file-h" data-testid="settings-file">
			<div class="ch">
				<span class="hic"><Icon name="archive" size={15} /></span>
				<h2 id="file-h">All settings as one file</h2>
			</div>
			<p class="muted">One file with every Harbor setting and quality rule, to put back after a reinstall. Keys and passwords are not in it; you type those again. For everything (titles, history, users too) use <a href={to('/settings/backups')}>Backups</a>.</p>
			<div class="btns">
				<button type="button" class="btn primary" disabled={saving} onclick={saveFile}><Icon name="download" size={15} />{saving ? 'Saving…' : 'Save settings file'}</button>
				<button type="button" class="btn" onclick={() => fileInput?.click()}><Icon name="upload" size={15} />Put back from a file</button>
				<input class="sr-only" type="file" accept="application/json,.json" bind:this={fileInput} onchange={pickFile} />
			</div>
			{#if loaded}
				<div class="confirm">
					<p><b>{loadedName}</b> was saved {loaded.saved_at ? whenWords(loaded.saved_at, now) : 'some time ago'}. It holds {Object.keys(loaded.pages).length} settings pages and {loaded.quality_rules.length} quality rules. Putting it back changes those settings now (each change shows up above, with Undo).</p>
					<div class="btns">
						<button type="button" class="btn primary" disabled={putting} onclick={putBack}>{putting ? 'Putting back…' : 'Put these settings back'}</button>
						<button type="button" class="btn" disabled={putting} onclick={() => (loaded = null)}>Cancel</button>
					</div>
				</div>
			{/if}
		</section>
	{/if}
</div>

<style>
	.chg { display: grid; gap: 18px; }
	.muted { color: var(--text-muted); }
	.ph h1 { margin: 0; font: 600 24px/1.2 var(--font-ui); }
	.ph p { margin: 4px 0 0; font-size: 14px; }
	.card { background: var(--surface-1); border: 1px solid var(--line); border-radius: 12px; overflow: hidden; }
	.empty { margin: 0; padding: 22px 18px; font-size: 14px; }
	.row { display: flex; align-items: flex-start; gap: 14px; padding: 13px 18px; border-top: 1px solid var(--line); }
	.row:first-child { border-top: 0; }
	.grow { flex: 1; min-width: 0; display: grid; gap: 6px; }
	.what { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 14px; font-size: 15px; }
	.what b { font-weight: 500; }
	.what time { font-size: 13px; white-space: nowrap; }
	.vals { margin: 0; padding: 0; list-style: none; display: grid; gap: 3px; font-size: 13.5px; }
	.vals li { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; color: var(--text-muted); }
	.vals .k { color: var(--text); }
	.vals .old { text-decoration: line-through; color: var(--text-faint); }
	.vals .new { color: var(--text); }
	.btn { display: inline-flex; align-items: center; justify-content: center; gap: 7px; height: 38px; padding: 0 14px; border-radius: 9px; border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text); font: 500 14px/1 var(--font-ui); text-decoration: none; cursor: pointer; white-space: nowrap; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-2); }
	.btn:disabled { opacity: 0.55; }
	.btn.sm { height: 32px; padding: 0 13px; font-size: 13.5px; }
	.btn.ghost { border-color: transparent; color: var(--accent-text); }
	.btn.primary { background: var(--accent); border-color: var(--accent); color: var(--accent-contrast, #fff); }
	.file { display: grid; gap: 10px; padding: 14px 18px; }
	.file p { margin: 0; font-size: 14px; line-height: 1.45; }
	.file a { color: var(--accent-text); }
	.ch { display: flex; align-items: center; gap: 10px; }
	.ch h2 { margin: 0; font: 600 16px/1.2 var(--font-ui); }
	.hic { width: 30px; height: 30px; border-radius: 8px; display: grid; place-items: center; flex: none; background: color-mix(in srgb, var(--accent) 16%, transparent); color: var(--accent-text); }
	.btns { display: flex; flex-wrap: wrap; gap: 10px; }
	.confirm { display: grid; gap: 10px; padding: 12px 14px; border-radius: 10px; background: var(--surface-2); }
	@media (max-width: 599px) {
		.row { flex-wrap: wrap; padding: 12px 14px; }
	}
</style>
