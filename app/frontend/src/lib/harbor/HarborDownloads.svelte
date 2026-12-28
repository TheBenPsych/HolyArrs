<!-- Angler's Downloads: Right now (speed, VPN, space, what is coming in with a
     bar each, what is next, what other apps started), Stuck (each with what was
     tried and its choices), Still looking, Finished and Copies turned down.
     Each is a page of the Downloads menu. Pause all asks the download apps
     whether they are really paused. -->
<script lang="ts">
	import { everyWhileVisible } from './while-visible.ts';
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import Icon from '#lib/ui/Icon.svelte';
	import Menu, { type MenuItem } from '#lib/ui/Menu.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { live } from '#lib/core/live.svelte.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import type { Decision, DownloadRow, LibraryFolder, ReleasePage, ReleaseView, TitleView } from '#lib/core/types.ts';
	import { libraryGrid } from '#lib/mediafiles/index.ts';
	import { plainReason } from '#lib/core/plain.ts';
	import { finishAt, whenHere } from './finish.ts';
	import { createFixes, fixPage } from './fixes.svelte.ts';
	import { moveRow } from './moving.ts';
	import HarborGroups from './HarborGroups.svelte';
	import HarborPast from './HarborPast.svelte';
	import HarborStory from './HarborStory.svelte';
	import HarborTide from './HarborTide.svelte';
	import HarborProblemDrawer from './HarborProblemDrawer.svelte';
	import { createBoardData } from './board-data.svelte.ts';
	import type { BoardCard } from './board.ts';
	import { spaceShort } from './home.ts';
	import {
		KIND_ONE, epShort, flowItems, nextWords, problemItems, problemKeys, rate, sizeShort,
		type FlowItem, type ProblemItem
	} from './activity.ts';

	type Tab = 'now' | 'problems' | 'looking' | 'finished' | 'skipped';
	type ClientView = { id: number; name: string; protocol: string; controls: boolean; status?: { paused: boolean; speed_limit: number; up_limit: number }; error?: string };
	type ClientHealth = { id: number; name: string; health: string };

	const manager = $derived(session.can('manage_library'));
	const params = $derived(page.url.searchParams);
	const tab = $derived<Tab>(((s) => (s?.startsWith('problem') ? 'problems' : s === 'finished' || s === 'done' ? 'finished' : s === 'skipped' || s === 'looking' ? s : 'now'))(params.get('show')));

	const inGroups = $derived(tab === 'skipped' && params.get('tab') === 'groups' && session.can('settings'));

	let rows = $state.raw<DownloadRow[]>([]);
	let decisions = $state<Decision[]>([]);
	let titles = $state(new Map<number, TitleView>());
	let health = $state<ClientHealth[]>([]);
	let freeBytes = $state<number | null>(null);
	let loaded = $state(false);
	let failed = $state('');
	let now = $state(new Date());
	let open = $state<ProblemItem | null>(null);

	const allProblems = $derived(problemItems(rows, decisions, titles, now.getTime()));
	// Every choice hides its row, can be undone for a few seconds, then goes out.
	const fixes = createFixes(() => load());
	const problems = $derived(fixes.left(allProblems));
	const kept = $derived(fixes.kept(allProblems));
	const flow = $derived(flowItems(rows, problemKeys(allProblems), titles));
	const speed = $derived(rows.reduce((n, r) => n + (r.speed || 0), 0));
	// Harbor's own first, then what other apps started, so the speed above adds up.
	const groups = $derived(
		[...new Set(['Angler', ...flow.coming.map((f) => f.by)])].map((by) => ({ by, items: flow.coming.filter((f) => f.by === by).sort((a, b) => Number(a.paused) - Number(b.paused) || (a.eta || Infinity) - (b.eta || Infinity)) }))
	);
	const moving = $derived(flow.coming.filter((f) => !f.paused));
	const doneAt = $derived(finishAt(moving.map((f) => ({ size: f.size, progress: f.progress, speed: f.bps, eta: f.eta })), now));

	// ---------- VPN: is the download app's address really another one? ----------
	type IpCheck = { setting: string; own_state: string; downloaders: { name: string; ips: string[]; same: boolean }[] };
	let ip = $state<IpCheck | null>(null);
	const down = $derived(health.filter((c) => c.health === 'offline' || c.health === 'degraded'));
	const vpn = $derived.by<{ words: string; tone: '' | 'good' | 'bad'; why: string }>(() => {
		if (down.length) return { words: 'Not answering', tone: 'bad', why: `${down.map((c) => c.name).join(', ')} is not answering, so nothing downloads.` };
		const seen = ip?.downloaders.filter((d) => d.ips.length) ?? [];
		if (seen.some((d) => d.same) && ip?.own_state === 'ok') return { words: 'Not hiding your address', tone: 'bad', why: 'Downloads go out with the same internet address as Angler.' };
		if (seen.length && ip?.own_state === 'ok') return { words: 'Working', tone: 'good', why: 'Downloads go out with a different internet address than yours.' };
		return { words: loaded ? "Can't tell" : '–', tone: '', why: 'Angler could not compare the two internet addresses. The check is in Settings, under Downloaders.' };
	});
	async function checkVpn() {
		if (session.can('settings')) ip = await api.get<IpCheck>('/settings/ip-check').catch(() => null);
	}

	async function load() {
		try {
			const [v, d, ts, f] = await Promise.all([
				api.get<{ downloads: DownloadRow[]; clients?: ClientHealth[] }>(manager ? '/downloads/view?limit=100&outside_limit=2000' : '/downloads/view?asked=1'),
				manager ? api.get<{ items: Decision[] }>('/needs-decision').catch(() => ({ items: [] as Decision[] })) : Promise.resolve({ items: [] as Decision[] }),
				titles.size ? Promise.resolve(null) : libraryGrid().catch(() => [] as TitleView[]),
				manager ? api.get<{ library_folders: LibraryFolder[] }>('/library-folders').catch(() => null) : Promise.resolve(null)
			]);
			rows = v.downloads ?? [];
			health = v.clients ?? [];
			decisions = d.items ?? [];
			if (ts) titles = new Map(ts.map((t) => [t.id, t]));
			if (f) {
				const frees = (f.library_folders ?? []).map((x) => x.free_space).filter((n) => n > 0);
				freeBytes = frees.length ? Math.max(...frees) : null;
			}
			failed = '';
		} catch (e) {
			failed = message(e);
		} finally {
			now = new Date();
			loaded = true;
		}
	}

	// ---------- Skipped copies (the old Blocklist) ----------
	let skipped = $state<{ list: ReleaseView[]; total: number } | null>(null);
	let skipLimit = $state(50);
	async function loadSkipped() {
		try {
			const r = await api.get<ReleasePage>(`/turned-down?limit=${skipLimit}&offset=0`);
			skipped = { list: r.releases ?? [], total: r.total ?? 0 };
		} catch (e) {
			skipped = { list: [], total: 0 };
			toasts.push('Could not read the skipped copies.', 'fail', { body: message(e) });
		}
	}
	async function allowAgain(r: ReleaseView) {
		try {
			await api.del(`/turned-down/${r.id}`);
			toasts.push('Angler may pick that copy again.', 'ok');
			await loadSkipped();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: message(e) });
		}
	}

	$effect(() => {
		if (tab === 'skipped' && skipped === null) void loadSkipped();
	});

	// ---------- Still looking: yes was said, and no good copy is there yet ----------
	const board = createBoardData();
	let boardRead = $state(false);
	$effect(() => {
		if (tab === 'looking') void untrack(() => board.load()).finally(() => (boardRead = true));
	});
	const wanted = $derived(board.cards.filter((c) => c.lane === 'looking' && !c.trouble && !kept.some((p) => p.titleId && p.titleId === c.titleId)));
	const seeking = $derived(wanted.filter((c) => !c.notOut));
	const notOut = $derived(wanted.filter((c) => c.notOut));
	const lookAgain = (key: string, id: number, name: string) => void act(key, () => api.post(`/titles/${id}/search`, {}), `Looking for ${name} now.`);
	const cardLine = (c: BoardCard) => [c.who ? `${c.who.split(/[,;]/)[0].trim()} asked` : '', c.nextLook && Date.parse(c.nextLook) > now.getTime() ? `looks again ${whenHere(new Date(c.nextLook), now)}` : c.line.charAt(0).toLowerCase() + c.line.slice(1)].filter(Boolean).join(', ');

	onMount(() => {
		void load();
		void checkVpn();
		void readClients();
		let soon: ReturnType<typeof setTimeout> | undefined;
		// Reading the list can itself send "download" news, so live reads keep 5 s apart.
		let last = 0;
		const later = () => {
			soon ??= setTimeout(() => {
				soon = undefined;
				last = Date.now();
				void load();
			}, Math.max(1200, last + 5000 - Date.now()));
		};
		const offs = ['import', 'slot', 'resync'].map((t) => live.on(t, later));
		// "A bit further along" only moves the numbers; anything else reads the list again.
		offs.push(
			live.on('download', (data) => {
				const moved = moveRow(rows, data);
				if (!moved) return later();
				rows = moved;
				now = new Date();
			})
		);
		const ticks = [everyWhileVisible(15_000, () => void load()), everyWhileVisible(60_000, () => void readClients()), everyWhileVisible(300_000, () => void checkVpn())];
		return () => ([...offs, ...ticks].forEach((o) => o()), clearTimeout(soon));
	});

	// ---------- Actions ----------
	let busy = $state(new Set<string>());
	async function act(key: string, run: () => Promise<unknown>, ok: string) {
		if (busy.has(key)) return;
		busy = new Set([...busy, key]);
		try {
			await run();
			toasts.push(ok, 'ok');
			await load();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: plainReason(message(e)).text });
		} finally {
			const n = new Set(busy);
			n.delete(key);
			busy = n;
		}
	}
	// Asked from the download apps themselves, so it is right after a restart or a pause made somewhere else.
	let pausedAll = $state(false);
	async function readClients() {
		if (!manager) return;
		try {
			const on = (await api.get<{ clients: ClientView[] }>('/downloads/clients')).clients.filter((c) => c.controls && c.status);
			pausedAll = on.length > 0 && on.every((c) => c.status!.paused);
		} catch {
			// The button keeps what it last knew.
		}
	}
	async function pauseAll() {
		const pause = !pausedAll;
		await act('all', async () => {
			const r = await api.post<{ clients: ClientView[] }>(pause ? '/downloads/pause-all' : '/downloads/resume-all');
			const bad = r.clients.filter((c) => c.controls && c.error);
			if (bad.length) throw new Error(`${bad[0].name}: ${bad[0].error}`);
			pausedAll = pause;
		}, pause ? 'Every download is paused.' : 'Every download started again.');
	}
	/** One action on a download: Harbor's own by its number, another app's through the download app that holds it. */
	const send = (f: FlowItem, own: string, bulk: string) =>
		f.outside ? api.post(`/downloaders/${f.outside.downloader}/bulk`, { action: bulk, hashes: [f.outside.hash] }) : api.post(`/downloads/${f.id}/${own}`, {});
	const mayAct = (f: FlowItem) => manager && (f.canAct || !!f.outside);
	const first = (f: FlowItem) => void act(f.key, () => send(f, 'top', 'top'), `${f.name} is first in line now.`);
	const pause = (f: FlowItem) => void act(f.key, () => (f.paused ? send(f, 'resume', 'start') : send(f, 'pause', 'pause')), f.paused ? `${f.name} started again.` : `${f.name} is paused.`);
	function flowMenu(f: FlowItem): MenuItem[] {
		return [
			{ label: 'Do this first', icon: 'arrowUpRight', onselect: () => first(f) },
			...(f.outside ? [] : [{ label: 'Get another copy', icon: 'refresh' as const, onselect: () => void act(f.key, () => api.post(`/downloads/${f.id}/mark-failed`), `Angler is getting another copy of ${f.name}.`) }]),
			...(f.titleId ? [{ label: 'Open its page', icon: 'arrowUpRight' as const, href: to(`/library/${f.titleId}`) }] : []),
			{ label: 'All the details (old page)', icon: 'list', href: to(`/downloads?old=1`) }
		];
	}

	// ---------- Speed limits ----------
	let limitOpen = $state(false);
	let clients = $state<ClientView[]>([]);
	let limits = $state<Record<number, number>>({});
	let limitErr = $state('');
	const MB = 1_000_000;
	async function openLimits() {
		limitOpen = true;
		limitErr = '';
		try {
			const r = await api.get<{ clients: ClientView[] }>('/downloads/clients');
			clients = r.clients.filter((c) => c.controls && !!c.status);
			limits = Object.fromEntries(clients.map((c) => [c.id, +((c.status?.speed_limit ?? 0) / MB).toFixed(1)]));
		} catch (e) {
			limitErr = message(e);
		}
	}
	async function saveLimits(e: SubmitEvent) {
		e.preventDefault();
		try {
			for (const c of clients) await api.put(`/downloaders/${c.id}/speed-limit`, { down: Math.round(Math.max(0, limits[c.id] || 0) * MB), up: c.status?.up_limit ?? 0 });
			limitOpen = false;
			toasts.push('Speed limit saved.', 'ok');
		} catch (err) {
			limitErr = message(err);
		}
	}

	const stuckNow = $derived(problems.length);
	const head = $derived.by<{ name: string; line: string }>(() => {
		const n = flow.coming.length;
		switch (tab) {
			case 'problems':
				if (!loaded) return { name: 'Stuck', line: 'Reading the downloads…' };
				return stuckNow ? { name: stuckNow === 1 ? '1 download is stuck' : `${stuckNow} downloads are stuck`, line: 'Angler needs a decision from you' } : { name: 'Nothing is stuck', line: 'Anything Angler cannot sort out by itself shows up here.' };
			case 'looking':
				return { name: 'Still looking', line: 'Angler tries these again by itself' };
			case 'finished':
				return { name: 'Finished', line: 'What came in and where it went' };
			case 'skipped':
				return { name: 'Copies turned down', line: 'So the same bad copy is never picked twice' };
		}
		if (!loaded) return { name: 'Downloads', line: 'Reading the downloads…' };
		if (pausedAll) return { name: 'Everything is paused', line: 'Nothing comes in until you start again.' };
		if (!n) return { name: 'Nothing is downloading', line: flow.next.length ? 'A few are waiting their turn.' : 'Say yes to a request and it starts here.' };
		return { name: `${n} downloading`, line: doneAt && !down.length ? `All here by about ${whenHere(doneAt, now)}` : '' };
	});
	const HEAD: Record<Tab, string> = { now: 'Downloads', problems: 'Stuck', looking: 'Still looking', finished: 'Finished', skipped: 'Copies turned down' };
	/** The stories turned over: the first is open by itself, the others when pressed. */
	let told = $state.raw(new Set<string>());
	function tell(key: string) {
		const n = new Set(told);
		if (!n.delete(key)) n.add(key);
		told = n;
	}
	/** A stuck one you told Angler to keep trying: its own search when it has one, else the title's. */
	const lookNow = (p: ProblemItem) => (p.decision ? void act(p.key, () => api.post(`/needs-decision/${p.slotId}/decide`, { action: 'search' }), `Looking for ${p.name} now.`) : lookAgain(p.key, p.titleId, p.name));
	const big = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
	const pageOf = (id: number) => (id ? to(`/library/${id}`) : undefined);
</script>

{#snippet nm(name: string, what: string)}<b>{name}{#if what}{' '}<span>{what}</span>{/if}</b>{/snippet}

{#snippet stuck(p: ProblemItem, n: number)}
	{@const page = fixPage(p)}
	{@const on = told.has(p.key) !== (n === 0)}
	<article class="hb-deck stuck" data-testid="harbor-problem-row">
		<div class="hb-row ask">
			<button type="button" class="c" onclick={() => (open = p)} aria-label="What happened to {p.name}"><HarborTide src={p.art} name={p.name} dim width={56} /></button>
			<div class="g">
				{@render nm(p.name, p.what)}
				<small>{KIND_ONE[p.kind]}{p.who ? `, ${p.who.split(/[,;]/)[0].trim()} asked` : ''}</small>
				<small class="bad">{big(p.reason)}</small>
			</div>
			{#if manager}
				<div class="hb-acts">
					{#if page}<a class="hb-btn y" href={page}>{p.fix.label}</a>
					{:else if p.fix.action === 'choose'}<button type="button" class="hb-btn y" onclick={() => (open = p)}>{p.fix.label}</button>
					{:else}<button type="button" class="hb-btn y" onclick={() => fixes.fix(p)}>{p.fix.label}</button>{/if}
					{#if !page && p.fix.action !== 'choose'}<button type="button" class="hb-btn" onclick={() => (open = p)}>Choose a copy</button>{/if}
					<button type="button" class="hb-btn" onclick={() => fixes.wait(p)}>Keep looking</button>
					<button type="button" class="hb-btn q" onclick={() => fixes.stop(p)}>Stop looking</button>
				</div>
			{/if}
		</div>
		{#if p.titleId}
			<div class="tried">
				<button type="button" aria-expanded={on} onclick={() => tell(p.key)}>What Angler tried<Icon name={on ? 'chevronUp' : 'chevronDown'} size={16} /></button>
				{#if on}<HarborStory {p} />{/if}
			</div>
		{/if}
	</article>
{/snippet}

{#snippet moves(f: FlowItem, n: number)}
	{@const secs = f.eta && f.eta > 0 && !f.paused && !pausedAll ? f.eta : 0}
	{@const still = f.paused || pausedAll}
	<div class="dl" data-testid="harbor-coming-row">
		<a class="cover" href={pageOf(f.titleId)} tabindex="-1" aria-hidden="true"><HarborTide src={f.art} name={f.name} width={50} /></a>
		<div class="words">
			{#if f.titleId}<a href={pageOf(f.titleId)}>{@render nm(f.name, f.what)}</a>{:else}{@render nm(f.name, f.what)}{/if}
			<small>{[KIND_ONE[f.kind], f.why, f.line].filter(Boolean).join(', ')}</small>
		</div>
		<div class="going">
			<span class="track" role="progressbar" aria-label="{f.name}" aria-valuemin="0" aria-valuemax="100" aria-valuenow={Math.round(f.progress * 100)}><i class:still style:width="{f.progress * 100}%"></i></span>
			<small>{Math.round(f.progress * 100)}%{f.done ? `, ${f.done}` : ''}{f.speed && !still ? `, ${f.speed}` : ''}</small>
		</div>
		<div class="eta">
			<b>{still ? 'Paused' : f.left ? big(f.left.replace(/ left$/, '')) : 'No time yet'}</b>
			{#if secs}<small>here {secs < 86_400 ? 'at ' : ''}{whenHere(new Date(now.getTime() + secs * 1000), now)}</small>{/if}
		</div>
		{#if mayAct(f)}
			<div class="tools">
				{#if n && !still}<button type="button" class="hb-btn q" disabled={busy.has(f.key)} onclick={() => first(f)}>First</button>{/if}
				<button type="button" class="hb-ib" aria-label={f.paused ? `Start ${f.name}` : `Pause ${f.name}`} title={f.paused ? 'Start' : 'Pause'} disabled={busy.has(f.key)} onclick={() => pause(f)}><Icon name={f.paused ? 'play' : 'pause'} size={19} /></button>
				<Menu label="More for {f.name}" items={flowMenu(f)} width={220} />
			</div>
		{/if}
	</div>
{/snippet}

{#snippet seek(c: BoardCard)}
	<div class="hb-row ask" data-testid="harbor-looking-row">
		<a class="c" href={pageOf(c.titleId ?? 0) ?? to(c.href)} tabindex="-1" aria-hidden="true"><HarborTide src={c.poster} name={c.name} dim width={50} /></a>
		<div class="g"><a href={pageOf(c.titleId ?? 0) ?? to(c.href)}>{@render nm(c.name, c.what ?? '')}</a><small>{big(cardLine(c))}</small></div>
		{#if manager && c.titleId && !c.notOut}
			<div class="hb-acts">
				<button type="button" class="hb-btn" disabled={busy.has(c.key)} onclick={() => lookAgain(c.key, c.titleId!, c.name)}>Look now</button>
				<a class="hb-btn q" href={to(`/library/${c.titleId}?tab=library`)}>Choose a copy</a>
			</div>
		{/if}
	</div>
{/snippet}

<svelte:head><title>{tab === 'now' ? 'Downloads' : HEAD[tab]} · Angler</title></svelte:head>

<section class="hd" data-testid="harbor-downloads">
	<header class="hb-head">
		<div><h1>{head.name}</h1>{#if head.line}<p>{head.line}</p>{/if}</div>
		{#if manager && tab === 'now'}
			<div class="hb-links">
				<button type="button" class="hb-btn" onclick={() => void openLimits()}><Icon name="gauge" size={17} />Speed limits</button>
				<button type="button" class="hb-btn" class:y={pausedAll} disabled={busy.has('all')} onclick={() => void pauseAll()}><Icon name={pausedAll ? 'play' : 'pause'} size={17} />{pausedAll ? 'Start again' : 'Pause all'}</button>
			</div>
		{/if}
	</header>

	{#if failed && !rows.length && tab !== 'finished' && tab !== 'skipped'}
		<div class="hb-empty"><b>Angler could not read the downloads</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
	{:else if tab === 'now'}
		<div class="facts">
			<div><span>Speed</span><b>{speed ? rate(speed) : 'Nothing moving'}</b></div>
			{#if session.can('settings') || down.length}<div title={vpn.why}><span>VPN</span><b class={vpn.tone}>{vpn.words}</b></div>{/if}
			{#if manager && freeBytes != null}<div><span>Free space</span><b>{spaceShort(freeBytes)}</b></div>{/if}
			<div><span>Coming in</span><b>{flow.coming.length} {flow.coming.length === 1 ? 'file' : 'files'}</b></div>
		</div>
		{#if stuckNow}
			<div class="alert" data-testid="harbor-stuck-line">
				<Icon name="alert" size={20} />
				<p><b>{stuckNow === 1 ? `${problems[0].name} is stuck.` : `${stuckNow} downloads are stuck.`}</b> {stuckNow === 1 ? `${big(problems[0].reason)}.` : 'They need a decision from you.'}</p>
				<a class="hb-btn" href={to('/downloads?show=problems')}>{stuckNow === 1 ? 'See why' : 'See them'}</a>
			</div>
		{/if}
		{#each groups as g (g.by)}
			<section class="hb-deck">
				<div class="hb-dh"><h2>{g.by === 'Angler' ? 'Right now' : `Started by ${g.by}`}</h2>{#if g.by !== 'Angler'}<small>Angler watches these too</small>{/if}</div>
				{#each g.items as f, n (f.key)}{@render moves(f, n)}{:else}
					<div class="hb-empty">{#if loaded}<b>Angler is not downloading anything</b>Say yes to a request and it starts here.{:else}Reading the downloads…{/if}</div>
				{/each}
			</section>
			{#if g.by === 'Angler' && flow.next.length}
				<section class="hb-deck">
					<div class="hb-dh"><h2>Next up</h2></div>
					{#each flow.next as f (f.key)}
						<div class="hb-row">
							<a class="c" href={pageOf(f.titleId)} tabindex="-1" aria-hidden="true"><HarborTide src={f.art} name={f.name} width={50} /></a>
							<div class="g">{@render nm(f.name, f.what)}<small>{f.stepLine}</small></div>
							{#if f.step !== 'Filing' && mayAct(f)}<button type="button" class="hb-btn q" disabled={busy.has(f.key)} onclick={() => first(f)}>Do this first</button>{/if}
						</div>
					{/each}
				</section>
			{/if}
		{/each}
	{:else if tab === 'problems'}
		{#each problems as p, n (p.key)}{@render stuck(p, n)}{/each}
		{#if kept.length}<p class="old"><a href={to('/downloads?show=looking')}>{kept.length === 1 ? `Angler keeps looking for ${kept[0].name}` : `Angler keeps looking for ${kept.length} more`}</a></p>{/if}
	{:else if tab === 'looking'}
		{#if kept.length || seeking.length}
			<section class="hb-deck">
				{#each kept as p (p.key)}
					<div class="hb-row ask">
						<button type="button" class="c" onclick={() => (open = p)} aria-label="What happened to {p.name}"><HarborTide src={p.art} name={p.name} dim width={50} /></button>
						<div class="g">{@render nm(p.name, p.what)}<small>{big(p.reason)}. {nextWords(p.retryAt, now)}</small></div>
						{#if manager}
							<div class="hb-acts">
								{#if p.titleId}<button type="button" class="hb-btn" disabled={busy.has(p.key)} onclick={() => lookNow(p)}>Look now</button>{/if}
								<button type="button" class="hb-btn q" onclick={() => (open = p)}>Choose a copy</button>
							</div>
						{/if}
					</div>
				{/each}
				{#each seeking as c (c.key)}{@render seek(c)}{/each}
			</section>
		{:else if loaded && boardRead}
			<div class="hb-empty"><b>Angler is not looking for anything</b>Something you said yes to waits here until a good copy turns up.</div>
		{:else}<p class="hb-empty">Reading…</p>{/if}
		{#if notOut.length}
			<section class="hb-deck">
				<div class="hb-dh"><h2>Not out yet</h2></div>
				{#each notOut as c (c.key)}{@render seek(c)}{/each}
			</section>
		{/if}
		{#if manager}<p class="old">For every gap in your Library, <a href={to('/library?show=missing')}>open Missing</a>.</p>{/if}
	{:else if tab === 'finished'}
		<HarborPast kinds={['import_done', 'import_partly_done', 'file_replaced']} other empty={['Nothing arrived yet', 'New files show up here as they land.']} />
	{:else}
		{#if session.can('settings')}
			<nav class="hb-tabs" aria-label="Show">
				<a href={to('/downloads?show=skipped')} aria-current={inGroups ? undefined : 'page'}>Copies{#if skipped?.total}<em>{skipped.total}</em>{/if}</a>
				<a href={to('/downloads?show=skipped&tab=groups')} aria-current={inGroups ? 'page' : undefined}>Release groups</a>
			</nav>
		{/if}
		{#if inGroups}<HarborGroups />
		{:else if skipped === null}
			<p class="hb-empty">Reading…</p>
		{:else if !skipped.list.length}
			<div class="hb-empty"><b>No copies were turned down</b>A copy Angler said no to, or one you blocked, is listed here.</div>
		{:else}
			<section class="hb-deck">
				{#each skipped.list as r (r.id)}
					<div class="hb-row">
						<a class="c" href={pageOf(r.title_id ?? 0)} tabindex="-1" aria-hidden="true"><HarborTide src={titles.get(r.title_id ?? 0)?.artwork?.[0]} name={r.title_name ?? '?'} dim width={50} /></a>
						<div class="g">{@render nm(r.title_name ?? 'A copy', [epShort(r.episode), r.size ? sizeShort(r.size) : ''].filter(Boolean).join(', '))}<small>{big(r.turned_down_for || r.reasons?.[0]?.text || 'Turned down')}</small><small class="file">{r.name}</small></div>
						{#if manager}<button type="button" class="hb-btn" onclick={() => void allowAgain(r)}>Allow it</button>{/if}
					</div>
				{/each}
			</section>
			{#if skipped.total > skipped.list.length}<p class="mid"><button type="button" class="hb-btn" onclick={() => ((skipLimit += 50), void loadSkipped())}>Show {skipped.total - skipped.list.length} more</button></p>{/if}
		{/if}
	{/if}
	{#if tab === 'now' || tab === 'problems'}<p class="old"><a href={to('/downloads?old=1')}>Open the old Downloads page</a> for every detail and setting.</p>{/if}
</section>

<HarborProblemDrawer bind:problem={open} {fixes} />

<Sheet bind:open={limitOpen} title="Speed limits" size="sm">
	<form class="limits" onsubmit={saveLimits}>
		{#if limitErr}<p class="bad">{limitErr}</p>{/if}
		{#each clients as c (c.id)}
			<label><span>{c.name}</span><span class="lin"><input type="number" min="0" step="0.5" bind:value={limits[c.id]} /> MB/s</span></label>
		{:else}
			{#if !limitErr}<p class="soft">Reading the download apps…</p>{/if}
		{/each}
		<p class="soft">0 means no limit.</p>
		<div class="lact"><button type="button" class="hb-btn q" onclick={() => (limitOpen = false)}>Cancel</button><button type="submit" class="hb-btn y" disabled={!clients.length}>Save</button></div>
	</form>
</Sheet>

<style>
	.hd { min-width: 0; padding-bottom: 48px; font-family: var(--font-ui); color: var(--text); }
	.hd > .hb-deck + .hb-deck { margin-top: 12px; }
	.hb-dh { margin-bottom: 0; }
	.hb-dh small { color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 10px; margin-bottom: 12px; }
	.facts > div { padding: 13px 18px 14px; border-radius: var(--r-c); background: var(--surface-1); }
	.facts span { display: block; color: var(--text-muted); font-size: var(--fs-2); }
	.facts b { font: 500 var(--fs-4)/1.35 var(--font-ui); }
	.good { color: var(--ok-text); }
	.bad { color: var(--fail-text); }
	.soft { margin: 0; color: var(--text-muted); font-size: var(--fs-2); }
	.alert { display: flex; align-items: center; gap: 8px 14px; flex-wrap: wrap; min-height: 58px; margin-bottom: 12px; padding: 8px 14px 8px 18px; border-radius: var(--r-c); background: var(--surface-1); box-shadow: inset 0 0 0 1px var(--fail); font-size: var(--fs-2); }
	.alert > :global(.icon) { flex: none; color: var(--fail); }
	.alert p { flex: 1 1 140px; min-width: 0; margin: 0; line-height: 1.4; }

	b { font: 500 var(--fs-3)/1.3 var(--font-ui); overflow-wrap: anywhere; }
	b span { color: var(--text-muted); font-weight: 400; }
	small { display: block; margin-top: 2px; font: 400 var(--fs-2)/1.4 var(--font-ui); }
	small:not(.bad) { color: var(--text-muted); }
	.words { min-width: 0; }
	.words a { color: inherit; text-decoration: none; }
	.words a:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }

	/* One download: cover, words, bar, when it is here, buttons. */
	.dl { display: grid; grid-template-columns: 50px minmax(0, 1.1fr) minmax(120px, 1fr) 126px auto; gap: 6px 18px; align-items: center; padding: 12px 0; }
	.dl + .dl { border-top: 1px solid var(--line); }
	.cover { display: block; border-radius: var(--r-cover); }
	.track { display: block; height: 6px; overflow: hidden; border-radius: var(--r-pill); background: var(--surface-3); }
	.track i { display: block; height: 100%; border-radius: inherit; background: var(--ok); transition: width var(--tide-speed) linear; }
	.track i.still { background: var(--text-muted); }
	.going small { margin-top: 7px; }
	.eta { text-align: end; white-space: nowrap; }
	.tools { display: flex; align-items: center; justify-content: flex-end; min-width: 146px; }

	.stuck + .stuck { margin-top: 12px; }
	.stuck .c { width: 56px; }
	.stuck .hb-acts { flex-wrap: wrap; justify-content: flex-end; max-width: 100%; }
	.tried { padding: 4px 0 10px; border-top: 1px solid var(--line); }
	.tried button { display: inline-flex; align-items: center; gap: 6px; min-height: 40px; padding: 0; border: 0; border-radius: var(--r-s); background: none; color: var(--text); font: 500 var(--fs-2)/1.2 var(--font-ui); cursor: pointer; }
	.tried button:focus-visible { outline: none; box-shadow: var(--focus-ring); }

	.hb-tabs { margin-bottom: 16px; }
	.file { overflow-wrap: anywhere; }
	.hb-row small.file { font-size: var(--fs-1); }
	.mid { display: grid; place-items: center; margin: 16px 0 0; }
	.old { margin: 24px 0 0; color: var(--text-muted); font-size: var(--fs-2); }
	.old a { color: var(--accent-text); }
	.limits { display: grid; gap: 14px; font-family: var(--font-ui); }
	.limits label { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
	.limits input { width: 90px; height: 40px; padding: 0 10px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: inherit; }
	.lin { display: inline-flex; align-items: center; gap: 8px; color: var(--text-muted); }
	.lact { display: flex; justify-content: flex-end; gap: 10px; }

	@media (max-width: 1100px) {
		.dl { grid-template-columns: 50px minmax(0, 1fr) auto; }
		.dl .cover { grid-row: 1 / 3; }
		.going { grid-area: 2 / 2 / 3 / 3; }
		.eta { grid-area: 2 / 3; }
		.tools { grid-area: 1 / 3; min-width: 0; margin-inline-end: -8px; }
		/* The words need the line; Do this first is in the menu too. */
		.tools .hb-btn { display: none; }
		.stuck .hb-row { flex-wrap: wrap; }
		.stuck .hb-acts { width: 100%; justify-content: flex-start; padding-inline-start: 71px; }
	}
	@media (max-width: 767px) {
		.hb-head .hb-links { width: 100%; }
		.hb-head .hb-btn { flex: 1; }
		.facts { grid-template-columns: 1fr 1fr; gap: 8px; }
		.facts > div { padding: 11px 14px 12px; }
		.facts b { font-size: var(--fs-3); }
		.stuck .hb-row .g { flex-basis: calc(100% - 80px); }
		.stuck .hb-row .hb-acts { display: grid; grid-template-columns: 1fr 1fr; padding-inline-start: 0; }
	}
</style>
