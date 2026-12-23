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
			toasts.push('That is not an Angler settings file', 'fail');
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
	<section class="hb-deck" aria-label="Settings changes">
		{#if events == null}
			<p class="hb-empty">Reading the changes…</p>
		{:else if failed && !rows.length}
			<p class="hb-empty">Could not read the changes: {failed}</p>
		{:else if !rows.length}
			<p class="hb-empty">No settings have changed yet.</p>
		{:else}
			{#each rows as c (c.id)}
				{@const e = byId.get(c.id)}
				<div class="hb-row" data-testid="change-row">
					<div class="g">
						<b>{e ? changeLine(e) : ''}</b><small><time datetime={c.at}>{whenWords(c.at, now)}</time></small>
						{#if c.changes.length}
							<ul class="vals">
								{#each c.changes as v (v.key)}<li><span class="k">{keyWords(v.key)}</span> <span class="old">{v.old}</span> <Icon name="arrow" size={12} /> <span class="new">{v.new}</span></li>{/each}
							</ul>
						{/if}
					</div>
					{#if canEdit && c.undo && c.before}
						<button type="button" class="hb-btn" disabled={busy === c.id} onclick={() => c.before && undo(c.id, c.path, c.before)}>{busy === c.id ? 'Undoing…' : 'Undo'}</button>
					{:else if c.path && !c.before && c.changes.length}
						<a class="hb-btn q" href={to(c.path.startsWith('/pick-rules/') ? '/settings' + c.path : c.path)} title="This page holds a key or password, so it is changed back on its own page">Open</a>
					{/if}
				</div>
			{/each}
		{/if}
	</section>

	{#if canEdit}
		<section class="hb-deck file" aria-labelledby="file-h" data-testid="settings-file">
			<div class="hb-dh"><h2 id="file-h">All settings as one file</h2></div>
			<p>One file with every Angler setting and quality rule, to put back after a reinstall. Keys and passwords are not in it; you type those again. For everything (titles, history, users too) use <a href={to('/settings/backups')}>Backups</a>.</p>
			<div class="hb-acts">
				<button type="button" class="hb-btn y" disabled={saving} onclick={saveFile}><Icon name="download" size={17} />{saving ? 'Saving…' : 'Save settings file'}</button>
				<button type="button" class="hb-btn" onclick={() => fileInput?.click()}><Icon name="upload" size={17} />Put back from a file</button>
				<input class="sr-only" type="file" accept="application/json,.json" bind:this={fileInput} onchange={pickFile} />
			</div>
			{#if loaded}
				<div class="confirm">
					<p><b>{loadedName}</b> was saved {loaded.saved_at ? whenWords(loaded.saved_at, now) : 'some time ago'}. It holds {Object.keys(loaded.pages).length} settings pages and {loaded.quality_rules.length} quality rules. Putting it back changes those settings now (each change shows up above, with Undo).</p>
					<div class="hb-acts">
						<button type="button" class="hb-btn y" disabled={putting} onclick={putBack}>{putting ? 'Putting back…' : 'Put these settings back'}</button>
						<button type="button" class="hb-btn" disabled={putting} onclick={() => (loaded = null)}>Cancel</button>
					</div>
				</div>
			{/if}
		</section>
	{/if}
</div>

<style>
	.chg { display: grid; gap: 16px; }
	.vals { display: grid; gap: 3px; margin: 6px 0 0; padding: 0; list-style: none; font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.vals li { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; color: var(--text-muted); }
	.vals .old { text-decoration: line-through; }
	.vals .new { color: var(--accent-text); }
	p { max-width: 76ch; margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	p b { color: var(--text); font-weight: 500; }
	p a { color: var(--accent-text); }
	.file .hb-acts { flex-wrap: wrap; margin-top: 14px; }
	.confirm { margin-top: 14px; padding: 14px 16px; border-radius: var(--r-b); background: var(--wait-soft); }
	.confirm p { color: var(--text); }
</style>
