<!-- The people who ask (redesign 4, batch 2, Ben 2026-12-21): one list instead
     of a window and a table. Each person's row says what their requests do
     (always yes, you decide, can't ask), how many they may ask for a week, and
     what came of what they asked for. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, message } from '#lib/core/api.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { ASK_RULE_NAME, bytesWords, permsFor, ruleOf, type AskRule } from './discover.ts';
	import { stepLimit, usedWords } from './requests.ts';

	type U = { id: number; name: string; role: string; perms: string[]; max_rating: string; state: string };
	type L = { user_id: number; movies_per_week: number | null; shows_per_week: number | null; music_per_week: number | null; no_limit: boolean; used: Record<string, number> };
	type Asker = { user_id: number; name: string; asked: number; arrived: number; waiting: number; bytes: number; mostly: string; watched: number; watch_known: boolean };
	type Row = { id: number; name: string; user?: U; limit?: L; asker?: Asker };

	const usersOk = $derived(session.can('users'));
	let rows = $state<Row[] | null>(null);
	let house = $state(0);
	let failed = $state('');
	let saving = $state<number | null>(null);

	async function load() {
		failed = '';
		try {
			const [a, u, l, s] = await Promise.all([
				api.get<{ people: Asker[] | null }>('/harbor/askers'),
				usersOk ? api.get<{ users: U[] }>('/users') : Promise.resolve({ users: [] as U[] }),
				usersOk ? api.get<{ limits: L[] }>('/ask-limits').catch(() => ({ limits: [] as L[] })) : Promise.resolve({ limits: [] as L[] }),
				usersOk ? api.get<{ movies_per_week: number }>('/settings/asks').catch(() => null) : Promise.resolve(null)
			]);
			house = s?.movies_per_week ?? 0;
			const askers = new Map((a.people ?? []).map((p) => [p.user_id, p]));
			const limits = new Map((l.limits ?? []).map((x) => [x.user_id, x]));
			const list: Row[] = (u.users ?? []).filter((x) => x.state !== 'disabled').map((x) => ({ id: x.id, name: x.name, user: x, limit: limits.get(x.id), asker: askers.get(x.id) }));
			const have = new Set(list.map((r) => r.id));
			for (const p of askers.values()) if (!have.has(p.user_id)) list.push({ id: p.user_id, name: p.name, asker: p });
			rows = list.sort((x, y) => (y.asker?.asked ?? 0) - (x.asker?.asked ?? 0) || x.name.localeCompare(y.name));
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	const RULES: Exclude<AskRule, 'owner'>[] = ['auto', 'approve', 'cant'];
	const profile = (r: Row) => {
		if (r.id === session.s.id) return 'You';
		if (!r.user) return '';
		return r.user.role === 'owner' ? 'Owner' : r.user.role === 'admin' ? 'Admin' : r.user.max_rating ? 'Kids profile' : 'Adult';
	};
	/** Someone who may approve requests never waits for a yes; that is set in Settings, Users. */
	const fixedRule = (u: U) => u.role === 'owner' || u.perms.includes('approve');
	const swap = (id: number, change: (r: Row) => Row) => (rows = rows?.map((r) => (r.id === id ? change(r) : r)) ?? null);

	async function setRule(r: Row, rule: Exclude<AskRule, 'owner'>) {
		if (!r.user || ruleOf(r.user) === rule) return;
		const old = r.user;
		const perms = permsFor(rule, old.perms);
		swap(r.id, (x) => ({ ...x, user: { ...old, perms } }));
		try {
			await api.put(`/users/${r.id}`, { perms });
			toasts.push(`${r.name}: ${ASK_RULE_NAME[rule].toLowerCase()}`, 'ok');
		} catch (e) {
			swap(r.id, (x) => ({ ...x, user: old }));
			toasts.push(`Could not change ${r.name}`, 'fail', { body: message(e) });
		}
	}

	const limitOf = (r: Row) => r.limit?.movies_per_week ?? house;
	// The buttons can be pressed fast; only where they end up is sent.
	const waits = new Map<number, ReturnType<typeof setTimeout>>();
	function step(r: Row, by: 1 | -1) {
		const n = stepLimit(limitOf(r), by);
		const l: L = r.limit ?? { user_id: r.id, no_limit: false, used: {}, movies_per_week: null, shows_per_week: null, music_per_week: null };
		swap(r.id, (x) => ({ ...x, limit: { ...l, movies_per_week: n, shows_per_week: n, music_per_week: n } }));
		clearTimeout(waits.get(r.id));
		waits.set(r.id, setTimeout(() => void saveLimit(r, n), 700));
	}
	async function saveLimit(r: Row, n: number) {
		waits.delete(r.id);
		saving = r.id;
		try {
			await api.request(`/ask-limits/${r.id}`, { method: 'PUT', body: { movies_per_week: n, shows_per_week: n, music_per_week: n }, keepalive: true });
		} catch (e) {
			toasts.push(`Could not change ${r.name}'s limit`, 'fail', { body: message(e) });
			void load();
		} finally {
			saving = null;
		}
	}
</script>

{#if failed}
	<div class="hb-empty"><b>Harbor could not read the people</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
{:else if !rows}
	<p class="hb-empty">Reading who asks for what…</p>
{:else if !rows.length}
	<div class="hb-empty"><b>Nobody has asked for anything yet</b>People show up here with their first request.</div>
{:else}
	<section class="hb-deck list" data-testid="harbor-askers">
		{#each rows as r (r.id)}
			{@const rule = r.user ? ruleOf(r.user) : null}
			<div class="p">
				<div class="who"><i aria-hidden="true">{r.name.trim().slice(0, 1).toUpperCase() || '?'}</i><div><b>{r.name}</b><small>{profile(r)}</small></div></div>
				{#if r.user && rule && !fixedRule(r.user)}
					<div class="seg" role="group" aria-label="{r.name}'s requests">
						{#each RULES as x (x)}<button type="button" aria-pressed={rule === x} onclick={() => void setRule(r, x)}>{ASK_RULE_NAME[x]}</button>{/each}
					</div>
				{:else}<div class="soft">{rule ? 'Always yes' : ''}</div>{/if}
				<div>
					{#if r.user && !fixedRule(r.user) && rule !== 'cant' && !r.limit?.no_limit}
						<div class="step" aria-busy={saving === r.id}>
							<button type="button" onclick={() => step(r, -1)} disabled={limitOf(r) === 1} aria-label="Fewer a week for {r.name}">−</button>
							<span aria-live="polite">{limitOf(r) > 0 ? `${limitOf(r)} a week` : 'No limit'}</span>
							<button type="button" onclick={() => step(r, 1)} disabled={limitOf(r) <= 0} aria-label="More a week for {r.name}">+</button>
						</div>
						<small>{usedWords(r.limit?.used)}</small>
					{:else if rule && rule !== 'cant'}<div class="soft">No limit</div>{/if}
				</div>
				<div class="came">
					{#if r.asker?.asked}{r.asker.arrived} of {r.asker.asked} arrived<small>{[r.asker.watch_known && r.asker.arrived ? `Watched ${r.asker.watched} of them` : '', r.asker.bytes > 0 ? bytesWords(r.asker.bytes) : ''].filter(Boolean).join(', ')}</small>{:else}<small>Nothing asked yet</small>{/if}
				</div>
			</div>
		{/each}
	</section>
	<p class="note">A limit counts movies, shows and music each on their own, and starts again every Monday. Watched is read from Glowfin and matched by name.</p>
{/if}

<style>
	.list { padding-block: 4px; font-family: var(--font-ui); }
	.p { display: grid; grid-template-columns: minmax(150px, 1.1fr) minmax(280px, 1.5fr) minmax(170px, 0.9fr) minmax(170px, 1.1fr); gap: 10px 24px; align-items: center; padding: 15px 0; }
	.p + .p { border-top: 1px solid var(--line); }
	.who { display: flex; align-items: center; gap: 12px; min-width: 0; }
	.who i { width: 40px; height: 40px; flex: none; display: grid; place-items: center; border-radius: 50%; background: var(--surface-2); color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); }
	b { color: var(--text); font: 500 var(--fs-3)/1.3 var(--font-ui); }
	small { display: block; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.soft { color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.came { color: var(--text); font: 400 var(--fs-3)/1.35 var(--font-ui); }
	.seg { display: flex; padding: 3px; border-radius: var(--r-b); background: var(--surface-2); }
	.seg button { flex: 1; min-height: 36px; padding: 0 9px; border: 0; border-radius: var(--r-s); background: none; color: var(--text-muted); font: 400 var(--fs-2)/1.1 var(--font-ui); white-space: nowrap; cursor: pointer; }
	.seg button:hover { color: var(--text); }
	.seg button[aria-pressed='true'] { background: var(--accent-fill); color: var(--accent-ink); font-weight: 500; }
	.step { display: flex; align-items: center; gap: 4px; margin-bottom: 3px; }
	.step button { width: 36px; height: 36px; padding: 0; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-4)/1 var(--font-ui); cursor: pointer; }
	.step button:hover:not(:disabled) { background: var(--surface-3); }
	.step button:disabled { opacity: 0.4; cursor: default; }
	.step span { min-width: 78px; color: var(--text); font: 400 var(--fs-3)/1 var(--font-ui); text-align: center; }
	.seg button:focus-visible, .step button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.note { max-width: 72ch; margin: 14px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	@media (max-width: 1100px) { .p { grid-template-columns: 1fr 1.3fr; } }
	@media (max-width: 767px) { .p { grid-template-columns: minmax(0, 1fr); } .seg button, .step button { min-height: 44px; } .step button { width: 44px; } }
</style>
