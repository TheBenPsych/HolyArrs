<!-- Harbor's Requests (redesign 3, part 3; Ben approved the pictures
     2026-11-30). Replaces Seerr's requests page. Needs you comes first with
     Turn down and Approve, plus Approve all (like on Home). Recently approved
     says where each request is now: coming in, waiting, problem or arrived.
     Tabs: Needs you, On the way, Arrived, Turned down, Everyone (who asks for
     what). Turning down asks for a short reason the person sees (Ben's Yes).
     Who can ask is one table: auto-approved or you approve, a weekly limit,
     Kids can't ask. HolyArrs's own page stays at ?old=1 and for one request's
     story (?ask=). -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { sized } from '#lib/core/tmdb-image.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { refreshInbox } from '#lib/core/inbox.svelte.ts';
	import type { Ask } from '#lib/core/types.ts';
	import { createBoardData } from './board-data.svelte.ts';
	import {
		agoWords, ASK_RULE_NAME, askKind, bytesWords, kindLook, limitWords, MOSTLY_WORD, parseRTab, permsFor, RTAB_NAME, ruleOf, tabOf, TURN_DOWN_REASONS, whereWord,
		type AskRule, type RTab
	} from './discover.ts';

	const data = createBoardData();
	const approver = $derived(data.approver);
	const usersOk = $derived(session.can('users'));

	let tab = $state<RTab>(parseRTab(page.url.searchParams.get('tab')));
	let who = $state<number | null>(null);
	let limit = $state(40);
	let approving = $state(false);
	let now = $state(new Date());
	let anime = $state(new Set<number>());

	onMount(() => {
		void data.load();
		const t = setInterval(() => (now = new Date()), 60_000);
		return () => clearInterval(t);
	});

	// Anime gets its own colour on a row: read once which Library shows are anime.
	$effect(() => {
		if (!data.loaded || anime.size || !data.asks.some((a) => a.kind === 'show' && a.title_id)) return;
		void api.get<{ titles?: { id: number; original_language?: string; genres?: string[] }[] }>('/titles?brief=1').then(
			(r) => (anime = new Set((r.titles ?? []).filter((t) => t.original_language === 'ja' && (t.genres ?? []).some((g) => /anim/i.test(g))).map((t) => t.id))),
			() => {}
		);
	});

	const byTab = $derived.by(() => {
		const out: Record<Exclude<RTab, 'everyone'>, Ask[]> = { needs: [], way: [], arrived: [], down: [] };
		for (const a of data.asks) out[tabOf(a)].push(a);
		out.needs.sort((x, y) => Date.parse(x.asked_at) - Date.parse(y.asked_at));
		out.way.sort((x, y) => Date.parse(y.decided_at ?? y.asked_at) - Date.parse(x.decided_at ?? x.asked_at));
		out.arrived.sort((x, y) => Date.parse(y.available_at ?? '') - Date.parse(x.available_at ?? ''));
		out.down.sort((x, y) => Date.parse(y.decided_at ?? '') - Date.parse(x.decided_at ?? ''));
		return out;
	});
	const cardOf = $derived(new Map(data.cards.filter((c) => c.askId != null).map((c) => [c.askId!, c])));
	/** Recently approved, under Needs you: on the way first, then what arrived in the last week. */
	const recent = $derived([...byTab.way, ...byTab.arrived.filter((a) => now.getTime() - Date.parse(a.available_at ?? '') < 7 * 86400_000)]);
	const listed = $derived.by(() => {
		const base = tab === 'needs' ? recent : tab === 'everyone' ? [] : byTab[tab];
		return who == null ? base : base.filter((a) => a.asked_by?.id === who || a.people?.some((p) => p.id === who));
	});
	const people = $derived.by(() => {
		const m = new Map<number, string>();
		for (const a of data.asks) if (a.asked_by) m.set(a.asked_by.id, a.asked_by.display_name || a.asked_by.name);
		return [...m.entries()].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
	});
	const needs = $derived(byTab.needs);

	function setTab(t: RTab) {
		tab = t;
		limit = 40;
		const u = new URL(page.url.href);
		if (t === 'needs') u.searchParams.delete('tab');
		else u.searchParams.set('tab', t);
		replaceState(u, page.state);
		if (t === 'everyone') void loadAskers();
	}

	const nameOf = (a: Ask) => a.asked_by?.display_name || a.asked_by?.name || 'Someone';
	const initial = (n: string) => n.trim().slice(0, 1).toUpperCase() || '?';
	const HUES = ['#62a8ff', '#f5b84a', '#f472b6', '#c084fc', '#4ad295', '#fb923c', '#3fd0c4'];
	const hue = (id: number | undefined) => HUES[(id ?? 0) % HUES.length];

	function askSub(a: Ask): { text: string; soon: boolean } {
		const notOut = a.step?.kind === 'not_out';
		const seasons = a.season_words || a.album_words || '';
		if (a.state === 'turned_down') return { text: a.note ? `“${a.note}”` : 'Turned down', soon: false };
		if (a.state === 'asked') return { text: [seasons, notOut ? a.step?.text || 'Not out yet' : a.year ? String(a.year) : ''].filter(Boolean).join(' · '), soon: notOut };
		if (a.state === 'available') return { text: `Arrived ${a.available_at ? new Date(a.available_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : ''}`.trim(), soon: false };
		const c = cardOf.get(a.id);
		return { text: c?.trouble || c?.line || a.step?.text || 'Waiting for a download spot', soon: false };
	}
	function where(a: Ask) {
		if (a.state === 'available') return whereWord('landed', false);
		if (a.state === 'turned_down') return { word: 'Turned down', tone: 'fail' as const };
		const c = cardOf.get(a.id);
		return whereWord(c?.lane, !!c?.trouble || !!a.problem);
	}

	// ---------- Approve, Approve all, Turn down ----------
	async function approve(a: Ask) {
		await data.answer(a.id, true);
	}
	async function approveAll() {
		const list = needs.slice();
		if (!list.length || approving) return;
		approving = true;
		let ok = 0;
		for (const a of list) {
			try {
				await api.post(`/asks/${a.id}/approve`, { note: '', library_folder_id: 0, pick_rules_id: 0 });
				ok++;
			} catch {
				// One that fails stays in Needs you.
			}
		}
		approving = false;
		toasts.push(ok === list.length ? `Approved all ${ok}` : `Approved ${ok} of ${list.length}`, ok ? 'ok' : 'fail', ok < list.length ? { body: 'The others stay in Needs you.' } : {});
		void refreshInbox();
		void data.load();
	}

	let downDialog = $state<HTMLDialogElement>();
	let downAsk = $state<Ask | null>(null);
	let reason = $state('');
	let own = $state('');
	let downBusy = $state(false);
	function askDown(a: Ask) {
		downAsk = a;
		reason = '';
		own = '';
		downDialog?.showModal();
	}
	async function turnDown() {
		if (!downAsk || downBusy) return;
		downBusy = true;
		const note = own.trim() || reason;
		await data.answer(downAsk.id, false, note);
		downBusy = false;
		downDialog?.close();
		downAsk = null;
	}

	// ---------- Who can ask ----------
	type U = { id: number; name: string; role: string; perms: string[]; max_rating: string; state: string };
	type L = { user_id: number; movies_per_week: number | null; shows_per_week: number | null; music_per_week: number | null; no_limit: boolean; used: Record<string, number> };
	let whoDialog = $state<HTMLDialogElement>();
	let users = $state<U[]>([]);
	let limits = $state<Map<number, L>>(new Map());
	let house = $state(0);
	let whoErr = $state('');
	let saving = $state<number | null>(null);
	async function openWho() {
		whoErr = '';
		whoDialog?.showModal();
		try {
			const [u, l, s] = await Promise.all([
				api.get<{ users: U[] }>('/users'),
				api.get<{ limits: L[] }>('/ask-limits'),
				api.get<{ movies_per_week: number }>('/settings/asks')
			]);
			users = (u.users ?? []).filter((x) => x.state !== 'disabled');
			const list = l.limits ?? [];
			limits = new Map(list.map((x) => [x.user_id, x]));
			house = s.movies_per_week ?? 0;
		} catch (e) {
			whoErr = message(e);
		}
	}
	const isKid = (u: U) => !!u.max_rating;
	const profile = (u: U) => (u.id === session.s.id ? 'You' : u.role === 'owner' ? 'Owner' : u.role === 'admin' ? 'Admin' : isKid(u) ? 'Kids profile' : 'Adult');
	async function setRule(u: U, rule: Exclude<AskRule, 'owner'>) {
		saving = u.id;
		const perms = permsFor(rule, u.perms);
		try {
			await api.put(`/users/${u.id}`, { perms });
			users = users.map((x) => (x.id === u.id ? { ...x, perms } : x));
			toasts.push(`${u.name}: ${ASK_RULE_NAME[rule]}`, 'ok');
		} catch (e) {
			toasts.push(`Could not change ${u.name}`, 'fail', { body: message(e) });
		} finally {
			saving = null;
		}
	}
	async function setLimit(u: U, v: string) {
		const n = v === 'house' ? null : Number(v);
		saving = u.id;
		try {
			await api.put(`/ask-limits/${u.id}`, { movies_per_week: n, shows_per_week: n, music_per_week: n });
			const old = limits.get(u.id);
			limits = new Map(limits).set(u.id, { ...(old ?? { user_id: u.id, no_limit: false, used: {} }), movies_per_week: n, shows_per_week: n, music_per_week: n } as L);
		} catch (e) {
			toasts.push(`Could not change ${u.name}'s limit`, 'fail', { body: message(e) });
		} finally {
			saving = null;
		}
	}

	// ---------- Everyone: who asks for what ----------
	type Asker = { user_id: number; name: string; asked: number; arrived: number; waiting: number; bytes: number; mostly: string; watched: number; watch_known: boolean };
	let askers = $state<Asker[] | null>(null);
	let askersErr = $state('');
	async function loadAskers() {
		if (askers || !approver) return;
		try {
			askers = (await api.get<{ people: Asker[] }>('/harbor/askers')).people ?? [];
		} catch (e) {
			askersErr = message(e);
		}
	}
	onMount(() => {
		if (tab === 'everyone') void loadAskers();
	});
</script>

<section class="hr" data-testid="harbor-requests">
	<header class="hr-head">
		<span class="hr-ico" aria-hidden="true"><Icon name="requests" size={22} /></span>
		<h1>Requests</h1>
		<span class="hr-grow"></span>
		{#if usersOk}<button type="button" class="hr-btn" onclick={() => void openWho()} data-testid="harbor-who-can-ask"><Icon name="people" size={17} />Who can ask</button>{/if}
		{#if approver && needs.length}<button type="button" class="hr-btn primary" disabled={approving} onclick={() => void approveAll()} data-testid="harbor-approve-all"><Icon name="check" size={17} />{approving ? 'Approving…' : `Approve all ${needs.length}`}</button>{/if}
	</header>

	<nav class="hr-tabs" aria-label="Requests">
		{#each (approver ? ['needs', 'way', 'arrived', 'down', 'everyone'] : ['needs', 'way', 'arrived', 'down']) as RTab[] as x (x)}
			<button type="button" class:on={tab === x} aria-current={tab === x ? 'page' : undefined} onclick={() => setTab(x)}>{x === 'needs' && !approver ? 'Waiting' : RTAB_NAME[x]}{#if x === 'needs' && needs.length}<b>{needs.length}</b>{/if}</button>
		{/each}
	</nav>

	{#if data.failed && !data.loaded}
		<p class="hr-empty">Harbor could not load the requests: {data.failed}</p>
	{:else if !data.loaded}
		<p class="hr-empty">Loading…</p>
	{:else if tab === 'everyone'}
		{#if askersErr}
			<p class="hr-empty">Harbor could not read who asks for what: {askersErr}</p>
		{:else if !askers}
			<p class="hr-empty">Loading…</p>
		{:else if !askers.length}
			<p class="hr-empty">Nobody has asked for anything yet.</p>
		{:else}
			<div class="hr-table" role="table" aria-label="Who asks for what" data-testid="harbor-askers">
				<div class="tr th" role="row"><span role="columnheader">Person</span><span role="columnheader">Asked</span><span role="columnheader">Arrived</span><span role="columnheader">Space</span><span role="columnheader">Mostly</span><span role="columnheader">Watched what they asked</span></div>
				{#each askers as p (p.user_id)}
					<div class="tr" role="row">
						<span role="cell" class="hr-person"><i style:background={hue(p.user_id)}>{initial(p.name)}</i>{p.name}</span>
						<span role="cell">{p.asked}{#if p.waiting}<small> · {p.waiting} waiting</small>{/if}</span>
						<span role="cell">{p.arrived}</span>
						<span role="cell">{bytesWords(p.bytes)}</span>
						<span role="cell">{MOSTLY_WORD[p.mostly] ?? '–'}</span>
						<span role="cell">{#if !p.watch_known}<small>Watch history is off</small>{:else if p.arrived}{p.watched} of {p.arrived}{:else}–{/if}</span>
					</div>
				{/each}
			</div>
			<p class="hr-note">Watched is read from Glowfin's watch history and matched by name.</p>
		{/if}
	{:else}
		{#if tab === 'needs'}
			{#if needs.length}
				<ul class="hr-list needs" data-testid="harbor-needs-you">
					{#each needs as a (a.id)}
						{@const k = kindLook(askKind(a, !!a.title_id && anime.has(a.title_id)))}
						{@const sub = askSub(a)}
						<li class="hr-row" id="ask-{a.id}">
							<span class="hr-art">{#if a.poster}<img src={sized(a.poster, 'poster', 92)} alt="" loading="lazy" />{/if}</span>
							<span class="hr-words">
								<a href={to(`/requests?ask=${a.id}`)}>{a.name}</a>
								<small><i style:--c={k.color}></i><em style:color={k.color}>{k.one}</em>{sub.text}</small>
								{#if sub.soon}<small class="hr-soon">Arrives by itself when it comes out</small>{/if}
							</span>
							<span class="hr-who"><i style:background={hue(a.asked_by?.id)}>{initial(nameOf(a))}</i>{nameOf(a)} asked {agoWords(a.asked_at, now)}</span>
							{#if approver}
								<span class="hr-acts">
									<button type="button" class="hr-btn ghost" onclick={() => askDown(a)}>Turn down</button>
									<button type="button" class="hr-btn primary" onclick={() => void approve(a)} data-testid="harbor-approve"><Icon name="check" size={16} />Approve</button>
								</span>
							{/if}
						</li>
					{/each}
				</ul>
			{:else}
				<p class="hr-calm"><Icon name="check" size={18} />{approver ? 'Nothing needs you. Every request has an answer.' : 'Nothing waiting. Ask for something on Discover.'}</p>
			{/if}
			<div class="hr-sub">
				<h2>Recently approved</h2><span>where each one is now</span>
			</div>
		{/if}

		{#if people.length > 1 && approver}
			<div class="hr-people" role="group" aria-label="Person">
				<button type="button" class:on={who == null} onclick={() => (who = null)}>Everyone</button>
				{#each people as p (p.id)}<button type="button" class:on={who === p.id} onclick={() => (who = who === p.id ? null : p.id)}>{p.name}</button>{/each}
			</div>
		{/if}

		{#if listed.length}
			<ul class="hr-list" data-testid="harbor-request-list">
				{#each listed.slice(0, limit) as a (a.id)}
					{@const k = kindLook(askKind(a, !!a.title_id && anime.has(a.title_id)))}
					{@const sub = askSub(a)}
					{@const w = where(a)}
					<li class="hr-row slim" id="ask-{a.id}">
						<span class="hr-art">{#if a.poster}<img src={sized(a.poster, 'poster', 92)} alt="" loading="lazy" />{/if}</span>
						<span class="hr-words">
							<a href={a.title_id && a.state !== 'turned_down' ? to(`/library/${a.title_id}`) : to(`/requests?ask=${a.id}`)}>{a.name}</a>
							<small class:bad={w.word === 'Problem'}><i style:--c={k.color}></i><em style:color={k.color}>{k.one}</em>{sub.text}</small>
						</span>
						<span class="hr-who"><i style:background={hue(a.asked_by?.id)}>{initial(nameOf(a))}</i>{nameOf(a)}</span>
						<span class="hr-where {w.tone}"><i></i>{w.word}</span>
						<a class="hr-more" href={to(`/requests?ask=${a.id}`)} aria-label="The story of {a.name}"><Icon name="more" size={18} /></a>
					</li>
				{/each}
			</ul>
			{#if listed.length > limit}<div class="hr-morebox"><button type="button" class="hr-btn" onclick={() => (limit += 40)}>Show more ({listed.length - limit} left)</button></div>{/if}
		{:else}
			<p class="hr-empty">{tab === 'needs' ? 'Nothing approved lately.' : tab === 'way' ? 'Nothing on the way right now.' : tab === 'arrived' ? 'Nothing has arrived yet.' : 'Nothing was turned down.'}</p>
		{/if}
		<p class="hr-note"><a href={to('/requests?old=1')}>Open the old Requests page</a></p>
	{/if}
</section>

<dialog bind:this={downDialog} class="hr-dlg" aria-label="Turn down" onclose={() => (downAsk = null)}>
	{#if downAsk}
		<form method="dialog" class="hr-dlg-panel" onsubmit={(e) => (e.preventDefault(), void turnDown())}>
			<h2>Turn down {downAsk.name}?</h2>
			<p>{nameOf(downAsk)} sees the reason in Glowfin.</p>
			<div class="hr-reasons" role="group" aria-label="Reason">
				{#each TURN_DOWN_REASONS as r (r)}<button type="button" class:on={reason === r && !own.trim()} aria-pressed={reason === r} onclick={() => ((reason = r), (own = ''))}>{r}</button>{/each}
			</div>
			<label class="hr-own"><span>Or say it in your own words</span><input type="text" bind:value={own} maxlength="200" placeholder="Optional" /></label>
			<div class="hr-dlg-foot">
				<button type="button" class="hr-btn ghost" onclick={() => downDialog?.close()}>Cancel</button>
				<button type="submit" class="hr-btn danger" disabled={downBusy}>{downBusy ? 'Turning down…' : 'Turn down'}</button>
			</div>
		</form>
	{/if}
</dialog>

<dialog bind:this={whoDialog} class="hr-drawer" aria-label="Who can ask" onclick={(e) => e.target === whoDialog && whoDialog?.close()}>
	<div class="hr-drawer-panel">
		<header>
			<div><h2>Who can ask</h2><p>People come from Jellyfin. Everyone but Kids can ask for every kind.</p></div>
			<button type="button" class="hr-x" onclick={() => whoDialog?.close()} aria-label="Close"><Icon name="x" size={20} /></button>
		</header>
		{#if whoErr}
			<p class="hr-empty">Harbor could not read the people: {whoErr}</p>
		{:else}
			<div class="hr-who-table" role="table" aria-label="Who can ask">
				<div class="wr th" role="row"><span role="columnheader">Person</span><span role="columnheader">Profile</span><span role="columnheader">Their requests</span><span role="columnheader">Limit</span><span role="columnheader">Every kind</span></div>
				{#each users as u (u.id)}
					{@const rule = ruleOf(u)}
					{@const l = limits.get(u.id)}
					<div class="wr" role="row">
						<span role="cell" class="hr-person"><i style:background={hue(u.id)}>{initial(u.name)}</i>{u.name}</span>
						<span role="cell">{profile(u)}</span>
						<span role="cell">
							{#if rule === 'owner' || u.id === session.s.id}
								<span class="hr-fixed">{ASK_RULE_NAME[rule]}</span>
							{:else}
								<select value={rule} disabled={saving === u.id} onchange={(e) => void setRule(u, e.currentTarget.value as Exclude<AskRule, 'owner'>)} aria-label="{u.name}'s requests">
									<option value="auto">Auto-approved</option>
									<option value="approve">You approve</option>
									<option value="cant">Can't ask</option>
								</select>
							{/if}
						</span>
						<span role="cell">
							{#if rule === 'owner' || rule === 'cant' || l?.no_limit}
								{rule === 'cant' ? '' : 'No limit'}
							{:else}
								<select value={l?.movies_per_week == null ? 'house' : String(l.movies_per_week)} disabled={saving === u.id} onchange={(e) => void setLimit(u, e.currentTarget.value)} aria-label="{u.name}'s weekly limit">
									<option value="house">{limitWords(null, house, false)} (usual)</option>
									{#each [3, 5, 10, 20] as n (n)}<option value={String(n)}>{n} a week</option>{/each}
									<option value="0">No limit</option>
								</select>
							{/if}
						</span>
						<span role="cell">{rule === 'cant' ? '' : 'Yes'}</span>
					</div>
				{/each}
			</div>
			<div class="hr-legend">
				<p><b>Auto-approved</b> means their requests start downloading right away.</p>
				<p><b>You approve</b> means their requests wait in Needs you (and send you a phone alert, outside quiet hours 10 PM to 9 AM).</p>
				<p><b>Limits</b> reset every Monday. A whole season counts as one.</p>
				<p>New Jellyfin people show up here by themselves.</p>
			</div>
		{/if}
	</div>
</dialog>

<style>
	.hr { display: grid; grid-template-columns: minmax(0, 1fr); gap: 18px; min-width: 0; padding: 8px 0 64px; font-family: var(--font-ui); }
	.hr-head { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
	.hr-grow { flex: 1; }
	.hr-ico { width: 44px; height: 44px; display: grid; place-items: center; border-radius: var(--r-b); background: color-mix(in srgb, var(--sea-requests) 16%, transparent); color: var(--sea-requests); }
	.hr-head h1 { margin: 0; font: 600 var(--fs-6)/1.15 var(--font-ui); letter-spacing: -0.01em; }
	.hr-btn { display: inline-flex; align-items: center; gap: 8px; height: 44px; padding: 0 18px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); text-decoration: none; white-space: nowrap; cursor: pointer; }
	.hr-btn:hover:not(:disabled) { background: var(--surface-3); }
	.hr-btn:disabled { opacity: 0.6; cursor: default; }
	.hr-btn.primary { border-color: transparent; background: var(--accent-fill); color: var(--accent-ink); font-weight: 600; }
	.hr-btn.primary:hover:not(:disabled) { background: var(--accent-fill-hover); }
	.hr-btn.ghost { border-color: transparent; background: transparent; }
	.hr-btn.danger { border-color: transparent; background: var(--fail); color: #fff; font-weight: 600; }
	.hr-btn:focus-visible, .hr-tabs button:focus-visible, .hr-people button:focus-visible, .hr-reasons button:focus-visible, .hr-x:focus-visible, .hr-more:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hr-tabs { display: flex; gap: 30px; border-bottom: 1px solid var(--line); overflow-x: auto; scrollbar-width: none; }
	.hr-tabs button { flex: none; display: flex; align-items: center; gap: 8px; padding: 6px 0 14px; border: 0; border-bottom: 2px solid transparent; margin-bottom: -1px; background: none; color: var(--text-muted); font: 500 var(--fs-3)/1 var(--font-ui); cursor: pointer; }
	.hr-tabs button.on { color: var(--text); border-bottom-color: var(--text); }
	.hr-tabs b { min-width: 22px; height: 22px; padding: 0 6px; display: grid; place-items: center; border-radius: var(--r-b); background: var(--sea-requests); color: #2a0718; font: 600 var(--fs-1)/1 var(--font-ui); }
	.hr-list { list-style: none; margin: 0; padding: 0; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); overflow: hidden; }
	.hr-row { display: grid; grid-template-columns: 62px minmax(0, 1fr) auto auto; gap: 20px; align-items: center; min-height: 112px; padding: 14px 20px; border-top: 1px solid var(--line); }
	.hr-row:first-child { border-top: 0; }
	.hr-row.slim { grid-template-columns: 50px minmax(0, 1fr) minmax(90px, 0.35fr) 130px 36px; min-height: 96px; }
	.hr-art { width: 62px; height: 92px; border-radius: var(--r-s); overflow: hidden; background: var(--surface-3); }
	.slim .hr-art { width: 50px; height: 75px; }
	.hr-art img { width: 100%; height: 100%; object-fit: cover; display: block; }
	.hr-words { display: grid; gap: 6px; min-width: 0; }
	.hr-words a { color: var(--text); font: 500 var(--fs-4)/1.25 var(--font-ui); text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hr-words a:hover { text-decoration: underline; }
	.hr-words small { display: flex; align-items: center; gap: 8px; color: var(--text-muted); font-size: var(--fs-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.hr-words small.bad { color: var(--text-muted); }
	.hr-words i { width: 7px; height: 7px; border-radius: 50%; background: var(--c); flex: none; }
	.hr-words em { font-style: normal; }
	.hr-words .hr-soon { color: var(--wait-text); }
	.hr-who, .hr-person { display: inline-flex; align-items: center; gap: 10px; color: var(--text); font-size: var(--fs-3); white-space: nowrap; }
	.hr-who i, .hr-person i { width: 30px; height: 30px; flex: none; display: grid; place-items: center; border-radius: 50%; color: #0c1420; font: 600 var(--fs-2)/1 var(--font-ui); font-style: normal; }
	.hr-acts { display: flex; align-items: center; gap: 10px; }
	.hr-where { display: inline-flex; align-items: center; gap: 8px; font-size: var(--fs-3); }
	.hr-where i { width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
	.hr-where.info { color: var(--info-text); }
	.hr-where.wait { color: var(--text-muted); }
	.hr-where.fail { color: var(--fail-text); }
	.hr-where.ok { color: var(--ok-text); }
	.hr-more { width: 36px; height: 36px; display: grid; place-items: center; border-radius: var(--r-b); color: var(--text-muted); }
	.hr-more:hover { background: var(--surface-3); color: var(--text); }
	.hr-sub { display: flex; align-items: baseline; gap: 12px; margin-top: 8px; }
	.hr-sub h2 { margin: 0; font: 600 var(--fs-4)/1.2 var(--font-ui); }
	.hr-sub span { color: var(--text-muted); font-size: var(--fs-3); }
	.hr-people { display: flex; gap: 8px; flex-wrap: wrap; }
	.hr-people button { height: 40px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); cursor: pointer; }
	.hr-people button.on { border-color: var(--sea-requests); background: color-mix(in srgb, var(--sea-requests) 14%, transparent); }
	.hr-empty, .hr-note { margin: 4px 0; color: var(--text-muted); font-size: var(--fs-3); }
	.hr-note a { color: var(--text-muted); }
	.hr-calm { display: flex; align-items: center; gap: 10px; margin: 0; padding: 18px 20px; border: 1px solid var(--line); border-radius: var(--r-c); background: var(--surface-1); color: var(--ok-text); font-size: var(--fs-3); }
	.hr-morebox { display: grid; place-items: center; }
	.hr-table, .hr-who-table { border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; background: var(--surface-1); }
	.tr { display: grid; grid-template-columns: minmax(140px, 1.2fr) 0.7fr 0.6fr 0.7fr 0.7fr 1fr; gap: 16px; align-items: center; min-height: 62px; padding: 0 20px; border-top: 1px solid var(--line); font-size: var(--fs-3); }
	.tr.th, .wr.th { min-height: 46px; border-top: 0; color: var(--text-faint); font-size: var(--fs-2); }
	.tr small { color: var(--text-muted); }
	.hr-dlg { padding: 0; border: 0; background: transparent; color: var(--text); width: min(520px, calc(100vw - 32px)); }
	.hr-dlg::backdrop, .hr-drawer::backdrop { background: var(--scrim); }
	.hr-dlg-panel { display: grid; gap: 14px; padding: 24px; border: 1px solid var(--line-strong); border-radius: var(--r-c); background: var(--surface-1); font-family: var(--font-ui); }
	.hr-dlg-panel h2 { margin: 0; font: 600 var(--fs-4)/1.25 var(--font-ui); }
	.hr-dlg-panel p { margin: 0; color: var(--text-muted); font-size: var(--fs-3); }
	.hr-reasons { display: flex; flex-wrap: wrap; gap: 8px; }
	.hr-reasons button { height: 42px; padding: 0 16px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: transparent; color: var(--text); font: 500 var(--fs-3)/1 var(--font-ui); cursor: pointer; }
	.hr-reasons button.on { border-color: var(--accent); background: var(--accent-soft); }
	.hr-own { display: grid; gap: 8px; color: var(--text-muted); font-size: var(--fs-2); }
	.hr-own input { height: 44px; padding: 0 14px; border: 1px solid var(--line-strong); border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-3)/1 var(--font-ui); }
	.hr-own input:focus { outline: none; border-color: var(--accent); }
	.hr-dlg-foot { display: flex; justify-content: flex-end; gap: 10px; margin-top: 4px; }
	.hr-drawer { margin: 0 0 0 auto; padding: 0; border: 0; height: 100dvh; max-height: 100dvh; width: min(880px, 100vw); max-width: 100vw; background: transparent; color: var(--text); }
	.hr-drawer-panel { height: 100%; overflow: auto; display: grid; align-content: start; gap: 0; background: var(--surface-1); border-left: 1px solid var(--line-strong); font-family: var(--font-ui); }
	.hr-drawer-panel header { display: flex; align-items: flex-start; gap: 12px; padding: 24px 28px; border-bottom: 1px solid var(--line); }
	.hr-drawer-panel header > div { flex: 1; }
	.hr-drawer-panel h2 { margin: 0 0 4px; font: 600 var(--fs-5)/1.2 var(--font-ui); }
	.hr-drawer-panel header p { margin: 0; color: var(--text-muted); font-size: var(--fs-3); }
	.hr-x { width: 40px; height: 40px; display: grid; place-items: center; border: 0; border-radius: var(--r-b); background: transparent; color: var(--text-muted); cursor: pointer; }
	.hr-x:hover { background: var(--surface-2); color: var(--text); }
	.hr-who-table { border: 0; border-radius: 0; background: transparent; }
	.wr { display: grid; grid-template-columns: minmax(120px, 1fr) 0.9fr 1.3fr 1fr 0.6fr; gap: 14px; align-items: center; min-height: 66px; padding: 0 20px; border-bottom: 1px solid var(--line); font-size: var(--fs-3); }
	.wr select { width: 100%; height: 42px; padding: 0 12px; border: 1px solid var(--line-strong); border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.wr select:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.hr-fixed { display: inline-flex; align-items: center; height: 42px; padding: 0 12px; color: var(--text-muted); }
	.hr-legend { display: grid; gap: 10px; padding: 22px 28px; font-size: var(--fs-3); color: var(--text-muted); }
	.hr-legend p { margin: 0; }
	.hr-legend b { color: var(--text); font-weight: 600; }
	@media (max-width: 1100px) {
		.hr-row.slim { grid-template-columns: 44px minmax(0, 1fr) auto 36px; }
		.hr-row.slim .hr-who { display: none; }
	}
	@media (max-width: 767px) {
		.hr-ico { display: none; }
		.hr-head .hr-btn { height: 40px; padding: 0 12px; font-size: var(--fs-2); }
		.hr-tabs { gap: 20px; }
		.hr-tabs button { font-size: var(--fs-3); }
		.hr-row { grid-template-columns: 52px minmax(0, 1fr); gap: 12px; padding: 14px; }
		.hr-art { width: 52px; height: 78px; }
		.hr-who { grid-column: 2; font-size: var(--fs-2); }
		.hr-acts { grid-column: 1 / -1; }
		.hr-acts .hr-btn { flex: 1; justify-content: center; height: 52px; font-size: var(--fs-3); }
		.hr-row.slim { grid-template-columns: 44px minmax(0, 1fr) auto; }
		.hr-row.slim .hr-more { display: none; }
		.slim .hr-art { width: 44px; height: 66px; }
		.tr { grid-template-columns: minmax(0, 1fr) 0.6fr 0.6fr 0.8fr; padding: 0 14px; }
		.tr > :nth-child(5), .tr > :nth-child(3) { display: none; }
		.wr { grid-template-columns: minmax(0, 1fr) 1.3fr; row-gap: 6px; padding: 12px 16px; }
		.wr.th { display: none; }
		.wr > :nth-child(2), .wr > :nth-child(5) { display: none; }
		.wr > :nth-child(4) { grid-column: 2; }
		.hr-drawer-panel header { padding: 18px 16px; }
		.hr-legend { padding: 18px 16px calc(18px + env(safe-area-inset-bottom)); }
	}
</style>
