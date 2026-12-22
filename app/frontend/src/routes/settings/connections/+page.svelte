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
	<div class="hb-deck">
		{#if loading}
			<p class="hb-empty">Asking each app…</p>
		{:else}
			{#each cards as c (c.key)}
				<div class="hb-row">
					<span class="hb-sq {c.tone}"><Icon name={c.icon} size={20} /></span>
					<div class="g"><b>{c.name}</b><small>{c.sub}</small></div>
					<span class="how-it-is {c.tone}">{c.state}</span>
					<a class="hb-btn" href={to(c.href)}>{c.href === '/tower' ? 'Open' : 'Change'}</a>
				</div>
			{/each}
		{/if}
		<p class="add">To link another app, open its page: <a href={to('/settings/media-servers')}>Jellyfin</a>, <a href={to('/settings/downloaders')}>download apps</a> or <a href={to('/settings/alerts')}>alerts</a>.</p>
	</div>

	<section class="hb-deck" id="amp" aria-labelledby="amp-h" data-testid="settings-amp">
		<div class="hb-dh">
			<h2 id="amp-h">Game servers (AMP)</h2>
			{#if games?.set_up}<span class="how-it-is {games.problem ? 'amber' : 'ok'}">{games.problem ? 'Not signing in' : `${games.games.length} ${games.games.length === 1 ? 'server' : 'servers'}`}</span>{/if}
		</div>
		<p>Harbor signs in to AMP with its own account. Then Minecraft, Palworld, Valheim and the rest show on the Tower page with who is playing and a Start or Stop button. It never changes anything else in AMP.</p>
		{#if canEdit}
			<form onsubmit={(e) => { e.preventDefault(); void saveAMP(); }}>
				<label>AMP address<input type="url" placeholder="http://192.168.1.105:8080" bind:value={amp.url} autocomplete="off" required /></label>
				<label>Harbor's AMP user name<input placeholder="harbor" bind:value={amp.username} autocomplete="off" required /></label>
				<label>Password<input type="password" bind:value={amp.password} autocomplete="new-password" placeholder={amp.set_up ? 'Saved' : ''} /></label>
				<div class="hb-acts">
					<button type="submit" class="hb-btn y" disabled={ampBusy}>{ampBusy ? 'Checking…' : 'Save and check'}</button>
					{#if amp.set_up}<button type="button" class="hb-btn" disabled={ampBusy} onclick={() => saveAMP(true)}>Forget AMP</button>{/if}
				</div>
			</form>
			{#if games?.problem}<p class="warn">{games.problem}</p>{/if}
			<details>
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
	.conn { display: grid; gap: 16px; }
	p { max-width: 76ch; margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.add { padding: 12px 0 14px; border-top: 1px solid var(--line); }
	a:not(.hb-btn) { color: var(--accent-text); }
	.hb-sq.ok { background: var(--accent-soft); color: var(--accent-text); }
	.hb-sq.red { background: var(--fail-soft); color: var(--fail-text); }
	.hb-sq.grey { background: var(--surface-2); color: var(--text-muted); }
	.how-it-is { flex: none; color: var(--accent-text); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	.how-it-is.amber, .warn { color: var(--wait-text); }
	.how-it-is.red { color: var(--fail-text); }
	.how-it-is.grey { color: var(--text-muted); }
	form { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-top: 16px; }
	label { display: grid; gap: 6px; font: 500 var(--fs-2)/1.3 var(--font-ui); }
	input { min-width: 0; height: 42px; padding: 0 14px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-3)/1 var(--font-ui); }
	input:focus-visible, summary:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	form .hb-acts { grid-column: 1 / -1; }
	details { margin-top: 14px; }
	summary { width: fit-content; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); cursor: pointer; }
	summary:hover { color: var(--text); }
	ol { display: grid; gap: 6px; margin: 10px 0 0; padding-inline-start: 20px; font: 400 var(--fs-2)/1.5 var(--font-ui); }
	@media (max-width: 767px) {
		form { grid-template-columns: minmax(0, 1fr); }
		.hb-row { flex-wrap: wrap; }
		.how-it-is { margin-inline-start: 65px; flex: 1; }
	}
</style>
