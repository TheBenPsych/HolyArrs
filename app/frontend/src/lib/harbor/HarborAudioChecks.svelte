<!-- Harbor: audiobook checks (Ben 2026-11-30). Missing chapters, a narrator
     saved as the author, books in the wrong folder and loose files with no
     chapter names. Each has a Fix; every fix can be put back. Also the
     favourite narrators Harbor prefers when it picks an audiobook copy. -->
<script lang="ts">
	import Sheet from '#lib/ui/Sheet.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { AudioChecks } from './media.ts';

	let { open = $bindable(false), onchange }: { open?: boolean; onchange?: () => void } = $props();

	let checks = $state<AudioChecks | null>(null);
	let failed = $state('');
	let busy = $state('');
	let narrators = $state('');

	const WHAT: Record<string, string> = { missing: 'Chapters missing', narrator: 'Narrator saved as author', folder: 'In the wrong folder', names: 'No chapter names' };
	const FIX: Record<string, string> = { copy: 'Find a full copy', move: 'Move it', name: 'Name the chapters' };

	function take(c: AudioChecks) {
		checks = c;
		narrators = c.narrators.join(', ');
	}
	async function load() {
		failed = '';
		try {
			take(await api.get<AudioChecks>('/harbor/media/audio-checks'));
		} catch (e) {
			failed = message(e);
		}
	}
	async function post(path: string, body: unknown, done: string) {
		busy = path;
		try {
			take(await api.post<AudioChecks>(path, body));
			if (done) toasts.push(done, 'ok');
			onchange?.();
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
	$effect(() => {
		if (open && !checks) void load();
	});
</script>

<Sheet bind:open title="Audiobook checks" description={checks?.words} placement="right" size="lg">
	<div class="hm-drawer" data-testid="harbor-audio-checks">
		{#if failed}
			<p class="hm-bad">{failed}</p>
			<div><button type="button" class="hm-btn sm" onclick={() => void load()}>Try again</button></div>
		{:else if !checks}
			<p class="hm-note">Looking through the audiobooks…</p>
		{:else}
			<div class="hm-tools">
				<span class="hm-grow hm-note">Harbor checks every night and fixes what it safely can. Anything it isn't sure about waits here.</span>
				<button type="button" class="hm-btn sm" disabled={!!busy} onclick={() => void post('/harbor/media/audio-checks/run', {}, 'Checked every audiobook.')}><Icon name="refresh" size={15} />Check now</button>
			</div>

			<h3>Needs a look</h3>
			<div class="hm-list">
				{#if !checks.needs.length}<p class="hm-empty">Every audiobook looks right.</p>{/if}
				{#each checks.needs as c (c.id + c.what)}
					<div class="hm-row">
						<span class="hm-t"><b>{c.name}</b><span>{WHAT[c.what] ?? c.what} · {c.words}</span></span>
						<span class="hm-end">
							{#if c.fix === 'copy'}
								<a class="hm-btn sm" href={to(`/books/${c.id}?copy=audiobook`)}>{FIX.copy}</a>
							{:else}
								<button type="button" class="hm-btn sm primary" disabled={!!busy} onclick={() => void post('/harbor/media/audio-checks/fix', { id: c.id }, 'Fixed.')}>{FIX[c.fix]}</button>
							{/if}
						</span>
					</div>
				{/each}
			</div>

			{#if checks.fixed.length}
				<h3>Fixed lately</h3>
				<div class="hm-list">
					{#each checks.fixed.slice(0, 20) as f (f.at)}
						<div class="hm-row">
							<span class="hm-t"><b>{f.name}</b><span>{f.done} · {f.words}</span></span>
							<span class="hm-end">{#if f.undo}<button type="button" class="hm-btn sm ghost" disabled={!!busy} onclick={() => void post('/harbor/media/audio-checks/undo', { at: f.at }, 'Put back.')}>Put it back</button>{/if}</span>
						</div>
					{/each}
				</div>
			{/if}

			<h3>Favourite narrators</h3>
			<p class="hm-note">Optional. When there's a choice of audiobook copies, Harbor picks one read by these first.</p>
			<div class="hm-tools">
				<input class="hm-input hm-grow" bind:value={narrators} placeholder="For example: Ray Porter, Kate Reading" aria-label="Favourite narrators" />
				<button type="button" class="hm-btn sm" disabled={!!busy} onclick={() => void post('/harbor/media/narrators', { narrators: narrators.split(',').map((n) => n.trim()).filter(Boolean) }, 'Saved.')}>Save</button>
			</div>
		{/if}
	</div>
</Sheet>
