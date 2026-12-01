<!-- Harbor's Connections page (redesign 3, part 5; Ben approved the picture
     on 30 Nov 2026): every app Harbor talks to on one page, each with how it
     is doing right now and an Edit link to its own page. Game servers come
     from AMP, signed in with Harbor's own AMP account (set up here). -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { AlertView } from '#lib/core/types.ts';
	import type { DownloaderView } from '#lib/downloads/index.ts';
	import type { MediaServerView } from '#lib/mediaservers/index.ts';
	import { pageState, settingsNow } from '#lib/alerts/index.ts';
	import type { GamesAnswer, TowerPage } from '#lib/harbor/index.ts';

	interface Card {
		key: string;
		name: string;
		sub: string;
		state: string;
		tone: 'ok' | 'amber' | 'red' | 'grey';
		icon: IconName;
		href: string;
	}

	let servers = $state<MediaServerView[] | null>(null);
	let downloaders = $state<DownloaderView[] | null>(null);
	let alerts = $state<AlertView[] | null>(null);
	let tower = $state<TowerPage | null>(null);
	let games = $state<GamesAnswer | null>(null);

	let amp = $state({ url: '', username: '', password: '', set_up: false });
	let ampBusy = $state(false);
	const canEdit = $derived(session.can('settings'));

	async function load() {
		const [m, d, a, t, g, s] = await Promise.allSettled([
			api.get<{ media_servers: MediaServerView[] }>('/media-servers'),
			api.get<{ downloaders: DownloaderView[] }>('/downloaders'),
			api.get<{ alerts: AlertView[] }>('/alerts'),
			api.get<TowerPage>('/harbor/tower/page'),
			api.get<GamesAnswer>('/harbor/tower/games'),
			api.get<typeof amp>('/harbor/tower/amp')
		]);
		servers = m.status === 'fulfilled' ? m.value.media_servers ?? [] : [];
		downloaders = d.status === 'fulfilled' ? d.value.downloaders ?? [] : [];
		alerts = a.status === 'fulfilled' ? a.value.alerts ?? [] : [];
		tower = t.status === 'fulfilled' ? t.value : null;
		games = g.status === 'fulfilled' ? g.value : null;
		if (s.status === 'fulfilled') amp = s.value;
	}
	onMount(() => void load());

	// A page with something wrong on it says so; otherwise "Connected".
	function pageTone(href: string, on: boolean): Pick<Card, 'state' | 'tone'> {
		if (!on) return { state: 'Turned off', tone: 'grey' };
		const a = settingsNow.answer;
		const st = a ? pageState(a, href) : null;
		if (st?.state === 'attention') return { state: 'Needs a look', tone: 'red' };
		return { state: 'Connected', tone: 'ok' };
	}
	const host = (u: string) => u.replace(/^https?:\/\//, '').replace(/\/$/, '');
	const KIND_NAME: Record<string, string> = { jellyfin: 'Jellyfin', plex: 'Plex', emby: 'Emby', subsonic: 'Music server', kodi: 'Kodi', ntfy: 'ntfy', discord: 'Discord', email: 'Email', webhook: 'Web address', telegram: 'Telegram', gotify: 'Gotify', pushover: 'Pushover' };

	const cards = $derived.by((): Card[] => {
		const out: Card[] = [];
		for (const s of servers ?? []) out.push({ key: `m${s.id}`, name: s.name || KIND_NAME[s.kind], sub: `${KIND_NAME[s.kind] ?? s.kind} · ${host(s.url)}`, ...pageTone('/settings/media-servers', s.enabled), icon: 'play', href: '/settings/media-servers' });
		for (const d of downloaders ?? []) {
			const h = d.health?.state;
			const st: Pick<Card, 'state' | 'tone'> =
				h === 'not_answering' || h === 'sign_in_refused' ? { state: d.health.label || 'Not answering', tone: 'red' } : h === 'paused' ? { state: 'Paused', tone: 'amber' } : { state: d.active_downloads ? `Connected · ${d.active_downloads} ${d.active_downloads === 1 ? 'download' : 'downloads'}` : 'Connected', tone: 'ok' };
			out.push({ key: `d${d.id}`, name: d.name, sub: `Download app · ${host(d.url)}`, ...st, icon: d.protocol === 'usenet' ? 'usenet' : d.kind === 'plugin' ? 'music' : 'download', href: '/settings/downloaders' });
		}
		for (const a of alerts ?? []) out.push({ key: `a${a.id}`, name: a.name || KIND_NAME[a.kind], sub: `${KIND_NAME[a.kind] ?? a.kind} alerts${a.kind === 'ntfy' && a.topic ? ` · channel ${a.topic.slice(0, 12)}…` : ''}`, ...pageTone('/settings/alerts', a.enabled), icon: 'bell', href: '/settings/alerts' });
		out.push({
			key: 'glowfin',
			name: 'Glowfin helper',
			sub: 'Tower health, drives, apps and the black box',
			state: !tower ? 'Not answering' : !tower.linked ? 'Not shared yet' : tower.stale ? 'Quiet for a while' : 'Connected',
			tone: !tower || !tower.linked ? 'amber' : tower.stale ? 'amber' : 'ok',
			icon: 'tools',
			href: '/tower'
		});
		out.push({ key: 'botcheck', name: 'Bot-check helper', sub: 'FlareSolverr, for sites that ask "are you a robot"', state: 'Set on Search sites', tone: 'grey', icon: 'shield', href: '/settings/sources' });
		return out;
	});
	const loading = $derived(servers == null);

	async function saveAMP(forget = false) {
		ampBusy = true;
		try {
			amp = await api.put<typeof amp>('/harbor/tower/amp', forget ? { url: '' } : { url: amp.url, username: amp.username, password: amp.password });
			games = await api.get<GamesAnswer>('/harbor/tower/games').catch(() => null);
			if (forget) toasts.push('Harbor forgot AMP', 'ok');
			else if (games?.problem) toasts.push('Saved, but AMP said no', 'fail', { body: games.problem });
			else toasts.push(`Harbor can see ${games?.games.length ?? 0} game ${games?.games.length === 1 ? 'server' : 'servers'}`, 'ok');
		} catch (e) {
			toasts.push('AMP sign-in was not saved', 'fail', { body: message(e) });
		} finally {
			ampBusy = false;
		}
	}
</script>

<svelte:head><title>Connections · HolyArrs</title></svelte:head>

<div class="conn" data-testid="settings-connections">
	<header class="ph">
		<div>
			<h1>Connections</h1>
			<p class="muted">The other apps Harbor talks to. Replaces the Download clients, Media server and Connect pages.</p>
		</div>
	</header>

	{#if loading}
		<p class="muted">Asking each app…</p>
	{:else}
		<div class="cards">
			{#each cards as c (c.key)}
				<div class="cc">
					<div class="ch">
						<span class="hic {c.tone}"><Icon name={c.icon} size={15} /></span>
						<b>{c.name}</b>
						<a class="btn sm" href={to(c.href)}>{c.href === '/tower' ? 'Open' : 'Edit'}</a>
					</div>
					<span class="muted sub">{c.sub}</span>
					<span class="st {c.tone}"><i class="dot"></i>{c.state}</span>
				</div>
			{/each}
		</div>
		<p class="muted add">To connect another app, open its page: <a href={to('/settings/media-servers')}>Jellyfin</a>, <a href={to('/settings/downloaders')}>download apps</a> or <a href={to('/settings/alerts')}>alerts</a>.</p>
	{/if}

	<section class="card" id="amp" aria-labelledby="amp-h" data-testid="settings-amp">
		<div class="ch">
			<span class="hic {games?.set_up ? (games.problem ? 'amber' : 'ok') : 'grey'}"><Icon name="sparkle" size={15} /></span>
			<h2 id="amp-h">Game servers (AMP)</h2>
			{#if games?.set_up}<span class="st {games.problem ? 'amber' : 'ok'}"><i class="dot"></i>{games.problem ? 'Not signing in' : `${games.games.length} ${games.games.length === 1 ? 'server' : 'servers'}`}</span>{/if}
		</div>
		<p class="muted lede">Harbor signs in to AMP with its own account, then shows Minecraft, Palworld, Valheim and the rest on the Tower page with who is playing and a Start or Stop button. It never changes anything else in AMP.</p>
		{#if canEdit}
			<form class="ampf" onsubmit={(e) => { e.preventDefault(); void saveAMP(); }}>
				<label>AMP address<input type="url" placeholder="http://192.168.1.105:8080" bind:value={amp.url} autocomplete="off" required /></label>
				<label>Harbor's AMP user name<input placeholder="harbor" bind:value={amp.username} autocomplete="off" required /></label>
				<label>Password<input type="password" bind:value={amp.password} autocomplete="new-password" placeholder={amp.set_up ? 'Saved' : ''} /></label>
				<div class="row">
					<button type="submit" class="btn primary" disabled={ampBusy}>{ampBusy ? 'Checking…' : 'Save and check'}</button>
					{#if amp.set_up}<button type="button" class="btn" disabled={ampBusy} onclick={() => saveAMP(true)}>Forget AMP</button>{/if}
				</div>
			</form>
			{#if games?.problem}<p class="warn">{games.problem}</p>{/if}
			<details class="how">
				<summary>How to make Harbor's AMP account</summary>
				<ol>
					<li>Open AMP in your browser (usually <b>http://192.168.1.105:8080</b>, the page with your game servers).</li>
					<li>Go to <b>Configuration › User Management</b> and press <b>Create User</b>. Name it <b>harbor</b> and give it a password.</li>
					<li>Give it a role that can see and start your game servers (the built-in <b>Super Admins</b> role works; a smaller role needs "Start", "Stop" and "View" on each instance).</li>
					<li>Come back here, type the address, <b>harbor</b> and the password, then press <b>Save and check</b>.</li>
				</ol>
			</details>
		{/if}
	</section>
</div>

<style>
	.conn { display: grid; gap: 18px; }
	.muted { color: var(--text-muted); }
	.ph h1 { margin: 0; font: 600 24px/1.2 var(--font-ui); }
	.ph p { margin: 4px 0 0; font-size: 14px; }
	.cards { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
	.cc, .card { display: grid; gap: 8px; padding: 14px 16px; background: var(--surface-1); border: 1px solid var(--line); border-radius: 12px; min-width: 0; }
	.ch { display: flex; align-items: center; gap: 10px; min-width: 0; }
	.ch b, .ch h2 { flex: 1; min-width: 0; margin: 0; font: 600 15.5px/1.25 var(--font-ui); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.sub { font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.hic { width: 30px; height: 30px; border-radius: 8px; display: grid; place-items: center; flex: none; background: color-mix(in srgb, var(--ok) 16%, transparent); color: var(--ok); }
	.hic.amber { background: color-mix(in srgb, var(--wait) 18%, transparent); color: var(--wait); }
	.hic.red { background: color-mix(in srgb, var(--fail) 18%, transparent); color: var(--fail); }
	.hic.grey { background: var(--surface-3); color: var(--text-muted); }
	.st { display: inline-flex; align-items: center; gap: 7px; font-size: 13.5px; color: var(--ok); white-space: nowrap; }
	.st.amber { color: var(--wait); }
	.st.red { color: var(--fail); }
	.st.grey { color: var(--text-muted); }
	.dot { width: 8px; height: 8px; border-radius: 50%; background: currentColor; flex: none; }
	.btn { display: inline-flex; align-items: center; justify-content: center; gap: 6px; height: 38px; padding: 0 14px; border-radius: 9px; border: 1px solid var(--line-strong); background: var(--surface-1); color: var(--text); font: 500 14px/1 var(--font-ui); text-decoration: none; cursor: pointer; white-space: nowrap; flex: none; }
	.btn:hover:not(:disabled) { background: var(--surface-2); }
	.btn:disabled { opacity: 0.55; }
	.btn.sm { height: 30px; padding: 0 12px; font-size: 13px; }
	.btn.primary { background: var(--accent); border-color: var(--accent); color: var(--accent-contrast, #fff); }
	.add { margin: 0; font-size: 13.5px; }
	.add a { color: var(--accent-text); }
	.lede { margin: 0; font-size: 14px; line-height: 1.45; }
	.ampf { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; align-items: end; }
	.ampf label { display: grid; gap: 6px; font-size: 13.5px; color: var(--text-muted); }
	.ampf input { height: 40px; padding: 0 12px; border-radius: 9px; border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 400 15px/1 var(--font-ui); min-width: 0; }
	.ampf .row { grid-column: 1 / -1; display: flex; gap: 10px; }
	.warn { margin: 0; color: var(--wait-text, var(--wait)); font-size: 14px; }
	.how summary { cursor: pointer; color: var(--accent-text); font-size: 14px; }
	.how ol { margin: 10px 0 0; padding-left: 20px; display: grid; gap: 6px; font-size: 14px; line-height: 1.45; }
	@media (max-width: 760px) {
		.cards, .ampf { grid-template-columns: 1fr; }
	}
</style>
