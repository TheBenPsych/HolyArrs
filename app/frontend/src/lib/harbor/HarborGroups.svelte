<!-- Release groups (Downloads > Copies turned down): the teams that make the
     copies. Follow one to see each new copy of theirs in History, or to get
     them by itself. Which groups to prefer or never take is a quality rule. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { FollowedGroup } from '#lib/sources/index.ts';

	let groups = $state<FollowedGroup[] | null>(null);
	let failed = $state('');
	let name = $state('');
	let busy = $state(false);

	async function load() {
		try {
			groups = await api.get<FollowedGroup[]>('/followed-groups');
			failed = '';
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	async function act(run: () => Promise<unknown>, ok: string) {
		busy = true;
		try {
			await run();
			toasts.push(ok, 'ok');
			await load();
		} catch (e) {
			toasts.push('That did not work.', 'fail', { body: message(e) });
		} finally {
			busy = false;
		}
	}
	function follow(e: SubmitEvent) {
		e.preventDefault();
		const n = name.trim();
		if (n) void act(() => api.post('/followed-groups', { name: n }).then(() => (name = '')), `You follow ${n} now.`);
	}
	const seen = (g: FollowedGroup) => (g.releases ? `${g.releases} ${g.releases === 1 ? 'copy' : 'copies'} seen` : 'No copies seen yet');
</script>

<form class="add" onsubmit={follow}>
	<label class="hb-find"><input bind:value={name} maxlength="100" placeholder="A group's name, like SubsPlease" aria-label="A release group to follow" autocomplete="off" /></label>
	<button type="submit" class="hb-btn y" disabled={busy || !name.trim()}>Follow</button>
</form>

{#if failed && !groups}
	<div class="hb-empty"><b>Angler could not read the groups</b>{failed} <button type="button" class="hb-btn" onclick={() => void load()}>Try again</button></div>
{:else if !groups}
	<p class="hb-empty">Reading…</p>
{:else if !groups.length}
	<div class="hb-empty"><b>You follow no release groups</b>Follow one and each new copy it makes shows up in History.</div>
{:else}
	<section class="hb-deck" data-testid="harbor-groups">
		{#each groups as g (g.id)}
			<div class="hb-row ask">
				<div class="g"><b>{g.name}</b><small>{seen(g)}{g.auto_download ? '. New ones come in by themselves' : ''}</small></div>
				<div class="hb-acts">
					<button type="button" class="hb-btn" aria-pressed={g.auto_download} disabled={busy} onclick={() => void act(() => api.put(`/followed-groups/${g.id}`, { auto_download: !g.auto_download }), g.auto_download ? `New copies from ${g.name} wait for you now.` : `New copies from ${g.name} come in by themselves.`)}>{g.auto_download ? 'Stop getting them' : 'Get every new one'}</button>
					<button type="button" class="hb-btn q" disabled={busy} onclick={() => void act(() => api.del(`/followed-groups/${g.id}`), `You no longer follow ${g.name}.`)}>Unfollow</button>
				</div>
			</div>
		{/each}
	</section>
{/if}
<p class="more"><a href={to('/downloads/history?old=1&tab=groups')}>See what they made</a> or <a href={to('/settings/pick-rules')}>pick the groups to prefer or never take</a>.</p>

<style>
	.add { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 14px; }
	.add .hb-find { flex: 1 1 240px; width: auto; max-width: 420px; }
	.more { margin: 18px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.45 var(--font-ui); }
	.more a { color: var(--accent-text); }
</style>
