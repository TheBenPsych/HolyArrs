<!-- Harbor: Drop folders (Ben 2026-11-30). One for every kind: Music, Books,
     Manga and Movies and shows. Put files in and Harbor names and files them;
     anything it can't work out waits here with a question. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { to } from '#lib/core/paths.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import type { DropCard } from './media.ts';

	let drops = $state<DropCard[] | null>(null);
	let failed = $state('');
	let answers = $state<Record<string, string>>({});
	let busy = $state('');

	const ICON = { music: 'music', books: 'library', manga: 'image', video: 'film' } as const;
	const COLOR = { music: 'var(--sea-music)', books: 'var(--sea-books)', manga: 'var(--sea-manga)', video: 'var(--accent)' } as const;
	const ASK = { music: 'Artist - Song', books: 'Author - Book name', manga: 'Manga title', video: '' } as const;

	async function load() {
		failed = '';
		try {
			drops = (await api.get<{ drops: DropCard[] }>('/harbor/drops')).drops;
		} catch (e) {
			failed = message(e);
		}
	}
	onMount(() => void load());

	async function tell(kind: DropCard['kind'], file: string) {
		const said = (answers[kind + file] ?? '').trim();
		if (!said) return;
		busy = kind + file;
		const [a, b] = said.includes(' - ') ? said.split(' - ', 2) : ['', said];
		const body = kind === 'manga' ? { kind, file, title: said } : kind === 'music' ? { kind, file, artist: a.trim(), title: b.trim() } : { kind, file, author: a.trim(), title: b.trim() };
		try {
			drops = (await api.post<{ drops: DropCard[] }>('/harbor/drops/tell', body)).drops;
			toasts.push('Filed.', 'ok');
		} catch (e) {
			toasts.push(message(e), 'fail');
		} finally {
			busy = '';
		}
	}
</script>

<section class="hm-page" data-testid="harbor-drops">
	<nav><a class="hm-link hm-small" href={to('/tower')}><Icon name="chevronLeft" size={14} /> Tower</a></nav>
	<header class="hm-top">
		<span class="hm-ico" aria-hidden="true"><Icon name="inbox" size={22} /></span>
		<div class="hm-grow">
			<h1>Drop folders</h1>
			<span class="hm-sub">Put files in a Drop folder on Tower and Harbor names and files them. Anything it can't work out waits here.</span>
		</div>
		<button type="button" class="hm-btn" onclick={() => void load()}><Icon name="refresh" size={16} />Look again</button>
	</header>

	{#if failed}
		<div class="hm-card"><p class="hm-empty">{failed}</p></div>
	{:else if !drops}
		<p class="hm-note">Loading…</p>
	{:else}
		<div class="hm-two dr-grid">
			{#each drops as d (d.kind)}
				<div class="hm-card" data-testid="drop-{d.kind}">
					<div class="hm-card-h">
						<span class="hm-hic" style:--hm-c={COLOR[d.kind]}><Icon name={ICON[d.kind]} size={16} /></span>
						<h2>{d.name}</h2>
						<span class="hm-muted hm-small" style="margin-inline-start:auto">{d.folder ? `Media/${d.folder}` : ''}</span>
					</div>
					<div class="hm-rows">
						{#if d.error}<p class="hm-empty">{d.error}</p>{/if}
						{#if d.waiting}<div class="hm-row"><span class="hm-st amber"><i></i>{d.waiting} {d.waiting === 1 ? 'file' : 'files'} waiting to be sorted</span></div>{/if}
						{#each d.needs as f (f)}
							<div class="hm-row dr-ask">
								<span class="hm-t"><b title={f}>{f}</b><span>Harbor couldn't work this one out. What is it?</span></span>
								{#if ASK[d.kind]}
									<form class="hm-tools" onsubmit={(e) => (e.preventDefault(), void tell(d.kind, f))}>
										<input class="hm-input" placeholder={ASK[d.kind]} aria-label="What is {f}?" bind:value={answers[d.kind + f]} />
										<button type="submit" class="hm-btn sm primary" disabled={busy === d.kind + f || !(answers[d.kind + f] ?? '').trim()}>File it</button>
									</form>
								{/if}
							</div>
						{/each}
						{#each d.sorted.slice(0, 6) as s, i (i)}
							<div class="hm-row"><span class="hm-st"><i></i></span><span class="hm-t"><span>{s.text}</span></span></div>
						{/each}
						{#if !d.error && !d.waiting && !d.needs.length && !d.sorted.length}<p class="hm-empty">Empty. Nothing waiting.</p>{/if}
					</div>
					{#if d.note}<p class="hm-note dr-note">{d.note}</p>{/if}
				</div>
			{/each}
		</div>
	{/if}
</section>

<style>
	.dr-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
	.dr-ask { flex-wrap: wrap; }
	.dr-ask form { flex: 1 1 260px; }
	.dr-ask .hm-input { flex: 1; min-width: 0; height: 34px; }
	.dr-note { padding: 10px 18px 14px; border-top: 1px solid var(--line); }
	@media (max-width: 1100px) {
		.dr-grid { grid-template-columns: minmax(0, 1fr); }
	}
</style>
