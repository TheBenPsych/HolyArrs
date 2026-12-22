<!-- Harbor: Tower > Shrinker (redrawn in redesign 4, batch 6). How the
     night-time video shrinker on Tower is doing in one sentence, what to look
     at with its button, the last 7 nights, last night's files with Put back,
     and the settings as rows. Harbor only leaves notes in Tdarr's folder;
     Tower's helper does the work within 2 minutes. Server:
     health/harbor_shrinker.go. -->
<script lang="ts">
	import './harbor-tower.css';
	import HarborTitle from './HarborTitle.svelte';
	import { everyWhileVisible } from './while-visible.ts';
	import { onMount } from 'svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { api, message } from '#lib/core/api.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { toasts } from '#lib/core/toasts.svelte.ts';
	import { dayName, weekDots, weekWords } from './tower-bold.ts';
	import { AIM_CHOICES, DOWNLOAD_CHOICES, FLOOR_CHOICES, HEVC_CHOICES, aimMB, barHeights, goalBar, goalWords, hourWord, hoursWords, nightName, sameSettings, sizeWord, smaller, toggleFolder, withValue, type ShrinkSettings, type ShrinkView } from './shrinker.ts';

	let view = $state<ShrinkView | null>(null);
	let failed = $state(false);
	let busy = $state('');
	let edit = $state<ShrinkSettings | null>(null);
	let showAll = $state(false);
	const canAct = $derived(session.can('settings') && !session.kid);
	const changed = $derived(!!edit && !!view?.settings && !sameSettings(edit, view.settings));
	const bars = $derived(view ? barHeights(view.nights) : []);
	const gbar = $derived(view?.goal ? goalBar(view.goal) : null);
	const under = (f: { after_gb: number; movie: boolean }) => !!view?.settings && f.after_gb * 1000 < (f.movie ? view.settings.movie_min_mb : view.settings.episode_min_mb) * 0.9;
	const files = $derived(view ? (showAll ? view.files : view.files.slice(0, 8)) : []);
	const tdarrHref = $derived(typeof location === 'undefined' ? '#' : `${location.protocol}//${location.hostname}:8265`);
	const hours = Array.from({ length: 24 }, (_, h) => h);

	function take(v: ShrinkView) {
		view = v;
		failed = false;
		if (!changed) edit = v.settings ? { ...v.settings, folders_off: [...v.settings.folders_off] } : null;
	}

	async function load() {
		try {
			take(await api.get<ShrinkView>('/harbor/shrinker'));
		} catch {
			failed = true;
		}
	}

	async function act(key: string, body: Record<string, string>, done: string) {
		busy = key;
		try {
			take(await api.post<ShrinkView>('/harbor/shrinker/action', body));
			toasts.push(done, 'ok');
		} catch (e) {
			toasts.push('Could not ask Tower', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}

	async function save() {
		if (!edit) return;
		busy = 'save';
		try {
			const v = await api.put<ShrinkView>('/harbor/shrinker/settings', edit);
			edit = null;
			take(v);
			toasts.push('Saved. Tower puts the new settings in within a few minutes.', 'ok');
		} catch (e) {
			toasts.push('Could not save', 'fail', { body: message(e) });
		} finally {
			busy = '';
		}
	}

	function undo() {
		edit = view?.settings ? { ...view.settings, folders_off: [...view.settings.folders_off] } : null;
	}

	onMount(() => {
		void load();
		const t = everyWhileVisible(60_000, () => void load());
		return () => t();
	});
</script>

{#snippet pick(label: string, line: string, control: import('svelte').Snippet)}
	<div class="hb-row set"><div class="g"><b>{label}</b><small>{line}</small></div><div class="ctl">{@render control()}</div></div>
{/snippet}

<section class="tw" aria-label="Shrinker" data-testid="harbor-shrinker">
	<HarborTitle title={view ? view.headline : failed ? 'Harbor could not read the shrinker' : 'Shrinker'} sub={view ? (view.connected ? view.line : (view.why ?? '')) : failed ? 'Try again in a minute.' : 'Checking the shrinker…'}>
		{#snippet actions()}
			{#if view?.connected}
				{#if canAct}
					{#if view.skipping_tonight}
						<button type="button" class="hb-btn" onclick={() => act('skip', { action: 'unskip' }, 'Tonight is back on')} disabled={!!busy}><Icon name="play" size={17} />Run tonight after all</button>
					{:else}
						<button type="button" class="hb-btn" onclick={() => act('skip', { action: 'skip' }, 'Skipping tonight')} disabled={!!busy}><Icon name="moon" size={17} />Skip tonight</button>
					{/if}
				{/if}
				<a class="hb-btn q" href={tdarrHref} target="_blank" rel="noreferrer">Open Tdarr</a>
			{/if}
		{/snippet}
	</HarborTitle>

	{#if view?.connected}
		{#each view.things as th (th.key)}
			<div class="hb-note {th.tone === 'fail' ? 'bad' : th.tone === 'wait' ? 'wait' : ''}">
				<Icon name="alert" size={18} /><span><b>{th.title}</b> {th.line}</span>
				{#if canAct && th.fix && th.fix_label}<button type="button" class="hb-btn" onclick={() => act(th.key, { action: 'fix', fix: th.fix! }, 'Asked Tower. It does it within 2 minutes.')} disabled={!!busy}>{th.fix_label}</button>{/if}
			</div>
		{/each}

		<section class="hb-deck nights">
			<div class="sum">
				<p class="big">{sizeWord(view.saved_last_gb)}</p>
				<p>saved last night</p>
				<p class="more">{sizeWord(view.saved_week_gb)} in the last 7 nights{view.waiting ? `, ${view.waiting.toLocaleString('en-US')} files still to do` : ''}</p>
			</div>
			<ol>
				{#each view.nights as n, i (n.date)}
					<li aria-label="{nightName(n.date)}: {n.files} files, {sizeWord(n.saved_gb)} saved">
						<span class="amt">{n.saved_gb ? sizeWord(n.saved_gb) : ''}</span>
						<span class="box"><i class:last={i === view.nights.length - 1} style:height="{bars[i]}%"></i></span>
						<span class="nm">{nightName(n.date)}</span>
					</li>
				{/each}
			</ol>
		</section>

		<div class="hb-deck tw-read" style:--n={view.tiles.length}>
			{#each view.tiles as t (t.key)}
				{@const dots = weekDots([t.key], view.week, t.tone)}
				<div class="r" data-testid="shrinker-tile">
					<span class="tn"><i class="tw-dot {t.tone}"></i>{t.name}</span>
					<small class={t.tone}>{t.line}</small>
					<span class="week" role="img" aria-label="Last 7 days: {weekWords(dots)}">
						{#each dots as d, i (i)}<i class="tw-dot {d}" title={view.week?.days[i] ? dayName(view.week.days[i]) : ''}></i>{/each}
					</span>
				</div>
			{/each}
		</div>

		{#if view.settings && view.goal && gbar && view.goal.shrunk + view.goal.already_fine + view.goal.to_do > 0}
			<section class="hb-deck">
				<div class="hb-dh"><h2>Your whole library</h2><p>episodes {goalWords(view.settings.episode_min_mb, view.settings.episode_max_mb)}, movies {goalWords(view.settings.movie_min_mb, view.settings.movie_max_mb)}</p></div>
				<div class="goal" role="img" aria-label="{gbar.shrunk}% shrunk, {gbar.fine}% already fine, {gbar.todo}% still to do"><i class="done" style:width="{gbar.shrunk}%"></i><i class="fine" style:width="{gbar.fine}%"></i></div>
				<p class="key"><span><i class="done"></i>{view.goal.shrunk.toLocaleString('en-US')} shrunk</span><span><i class="fine"></i>{view.goal.already_fine.toLocaleString('en-US')} already fine or skipped</span><span><i></i>{view.goal.to_do.toLocaleString('en-US')} still to do</span></p>
				{#if view.goal.above}
					<details>
						<summary>{view.goal.above.toLocaleString('en-US')} {view.goal.above === 1 ? 'file is' : 'files are'} kept bigger on purpose, so they still look good</summary>
						{#each view.goal.above_files as f (f.path)}
							<div class="hb-row"><div class="g"><b>{f.name}</b><small>{sizeWord(f.after_gb)}, the goal stops at {sizeWord((f.movie ? view.settings.movie_max_mb : view.settings.episode_max_mb) / 1000)}</small></div></div>
						{/each}
					</details>
				{/if}
			</section>
		{/if}

		<section class="hb-deck">
			<div class="hb-dh"><h2>Last night's files</h2><p>{view.files.length ? `${view.files.length} shrunk. Put back any that look worse.` : ''}</p><span class="sp"></span>
				{#if view.files.length > 8}<button type="button" class="hb-btn q" onclick={() => (showAll = !showAll)}>{showAll ? 'Show fewer' : `Show all ${view.files.length}`}</button>{/if}
			</div>
			{#each files as f (f.path)}
				<div class="hb-row">
					<div class="g"><b>{f.name}</b><small class:under={under(f)}>{smaller(f.before_gb, f.after_gb)}{f.picture ? `, picture ${f.picture} of 100` : ''}{under(f) ? ', smaller than your goal' : ''}</small></div>
					<div class="cut" title="Done at {f.at.slice(11)}"><span class="tw-bar"><i style:width="{Math.max(3, Math.min(100, (f.after_gb / (f.before_gb || 1)) * 100))}%"></i></span><small>{sizeWord(f.before_gb)} to {sizeWord(f.after_gb)}</small></div>
					<div class="end">
						{#if f.put_back_asked}<small>Putting it back…</small>
						{:else if f.can_put_back && canAct}<button type="button" class="hb-btn q" aria-label="Put back {f.name}" onclick={() => act('put:' + f.path, { action: 'putback', path: f.path }, 'Putting the original back. It stays as it is from now on.')} disabled={!!busy}>Put back</button>
						{:else if !f.can_put_back}<small>Original gone</small>{/if}
					</div>
				</div>
			{:else}
				<p class="hb-empty">Nothing was shrunk last night.</p>
			{/each}
		</section>

		{#if edit}
			<section class="hb-deck sets">
				<div class="hb-dh"><h2>Settings</h2><p>{view.settings_pending ? 'New settings on their way to Tower' : 'Tower puts changes in within a few minutes'}</p></div>
				{#snippet hoursC()}
					<select bind:value={edit!.night_start} disabled={!canAct} aria-label="Start">{#each hours as h (h)}<option value={h}>{hourWord(h)}</option>{/each}</select><span>to</span><select bind:value={edit!.night_end} disabled={!canAct} aria-label="End">{#each hours as h (h)}<option value={h}>{hourWord(h)}</option>{/each}</select>
				{/snippet}
				{@render pick('Hours', hoursWords(edit.night_start, edit.night_end), hoursC)}
				{#snippet epC()}
					<input type="number" min="100" max="20000" step="50" bind:value={edit!.episode_min_mb} disabled={!canAct} aria-label="Episode goal from" /><span>to</span><input type="number" min="100" max="20000" step="50" bind:value={edit!.episode_max_mb} disabled={!canAct} aria-label="Episode goal to" /><span>MB</span>
				{/snippet}
				{@render pick('Episode goal', `Aims for about ${aimMB(edit.episode_min_mb, edit.episode_max_mb, edit.aim)} MB`, epC)}
				{#snippet moC()}
					<input type="number" min="100" max="50000" step="50" bind:value={edit!.movie_min_mb} disabled={!canAct} aria-label="Movie goal from" /><span>to</span><input type="number" min="100" max="50000" step="50" bind:value={edit!.movie_max_mb} disabled={!canAct} aria-label="Movie goal to" /><span>MB</span>
				{/snippet}
				{@render pick('Movie goal', `Aims for about ${aimMB(edit.movie_min_mb, edit.movie_max_mb, edit.aim)} MB`, moC)}
				{#snippet aimC()}<select bind:value={edit!.aim} disabled={!canAct} aria-label="Aim">{#each AIM_CHOICES as c (c.value)}<option value={c.value}>{c.label}</option>{/each}</select>{/snippet}
				{@render pick('Aim', 'Where inside the goal', aimC)}
				{#snippet floorC()}<select bind:value={edit!.floor_mb_min} disabled={!canAct} aria-label="Picture floor">{#each withValue(FLOOR_CHOICES, edit!.floor_mb_min, (v) => `About ${v} MB a minute`) as c (c.value)}<option value={c.value}>{c.label}</option>{/each}</select>{/snippet}
				{@render pick('Picture floor', 'Long ones stay bigger so they still look good', floorC)}
				{#snippet hevcC()}<select bind:value={edit!.hevc_max_cut} disabled={!canAct} aria-label="Files already HEVC">{#each withValue(HEVC_CHOICES, edit!.hevc_max_cut, (v) => `At most ${v}%`) as c (c.value)}<option value={c.value}>{c.label}</option>{/each}</select>{/snippet}
				{@render pick('Files already HEVC', 'Squeezing twice looks blocky', hevcC)}
				{#snippet checkC()}<label class="tick"><input type="checkbox" bind:checked={edit!.picture_check} disabled={!canAct} />Compare a few clips</label>{/snippet}
				{@render pick('Picture check', view.goal?.picture_check_works === false ? "Tower's video tools can't do it, so it is skipped" : 'Keeps the original if the new one looks worse', checkC)}
				{#snippet dlC()}<select bind:value={edit!.download_sizes} disabled={!canAct} aria-label="Download sizes">{#each DOWNLOAD_CHOICES as c (c.value)}<option value={c.value}>{c.label}</option>{/each}</select>{/snippet}
				{@render pick('Download sizes', 'In Sonarr and Radarr', dlC)}
				{#snippet keepC()}<input type="number" min="1" max="14" step="1" bind:value={edit!.backup_days} disabled={!canAct} aria-label="Days to keep originals" /><span>days</span>{/snippet}
				{@render pick('Keep originals for', 'So you can put one back', keepC)}
				{#snippet freeC()}<input type="number" min="50" max="5000" step="50" bind:value={edit!.min_free_gb} disabled={!canAct} aria-label="Free space to keep" /><span>GB</span>{/snippet}
				{@render pick('Keep free space', 'Waits when the disk gets this full', freeC)}
				{#snippet trimC()}<label class="tick"><input type="checkbox" bind:checked={edit!.trim_languages} disabled={!canAct} />Only English and the original</label>{/snippet}
				{@render pick('Sound and subtitles', edit.trim_languages ? 'Keeps English and the original language' : 'Keeps every language', trimC)}
				{#if view.folders.length}
					{#snippet foldC()}
						{#each view!.folders as f (f)}
							{@const on = !edit!.folders_off.includes(f)}
							<label class="tick"><input type="checkbox" checked={on} disabled={!canAct} onchange={() => edit && (edit.folders_off = toggleFolder(edit.folders_off, f))} />{f}</label>
						{/each}
					{/snippet}
					{@render pick('Folders', 'Only the ticked ones are shrunk', foldC)}
				{/if}
			</section>
			{#if canAct && changed}
				<div class="save">
					<span>You changed the settings.</span>
					<button type="button" class="hb-btn q" onclick={undo} disabled={!!busy}>Undo</button>
					<button type="button" class="hb-btn y" onclick={save} disabled={!!busy}>{busy === 'save' ? 'Saving…' : 'Save'}</button>
				</div>
			{/if}
		{/if}

		{#if view.notes.length}
			<details class="notes"><summary>What Tower's helper did lately</summary><ul>{#each view.notes as n, i (i)}<li>{n}</li>{/each}</ul></details>
		{/if}
	{/if}
</section>

<style>
	.nights { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); align-items: end; gap: 28px; padding: 24px; }
	.sum p { margin: 0; font: 400 var(--fs-3)/1.4 var(--font-ui); }
	.sum .big { font: 500 var(--fs-6)/1.1 var(--font-ui); letter-spacing: -0.015em; }
	.sum .more { margin-top: 8px; color: var(--text-muted); font-size: var(--fs-2); }
	ol { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 10px; margin: 0; padding: 0; list-style: none; }
	ol li { display: grid; justify-items: center; gap: 7px; min-width: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.2 var(--font-ui); }
	.amt { min-height: 17px; color: var(--text); white-space: nowrap; }
	.box { display: flex; align-items: flex-end; width: 100%; height: 96px; border-radius: var(--r-b); background: var(--surface-2); overflow: hidden; }
	.box i { width: 100%; background: var(--accent-soft); border-top: 2px solid var(--accent); }
	.box i.last { background: var(--accent); }
	.tn { display: flex; align-items: center; gap: 9px; }
	.r > .tn { color: var(--text); font-weight: 500; }
	small.fail { color: var(--fail-text) !important; }
	small:is(.wait, .under) { color: var(--wait-text) !important; }
	.week { display: flex; gap: 5px; margin-top: 8px; }
	.week .tw-dot { width: 7px; height: 7px; }
	.goal { display: flex; height: 14px; border-radius: var(--r-s); background: var(--surface-3); overflow: hidden; }
	.goal i { height: 100%; }
	.done { background: var(--accent); }
	.fine { background: color-mix(in srgb, var(--accent) 45%, var(--surface-3)); }
	.key { display: flex; flex-wrap: wrap; gap: 6px 20px; margin: 12px 0 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.key i { display: inline-block; width: 10px; height: 10px; margin-inline-end: 8px; border-radius: var(--r-s); }
	.key i:not([class]) { background: var(--surface-3); }
	details { margin-top: 14px; }
	summary { width: fit-content; padding: 6px 0; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); cursor: pointer; }
	summary:hover { color: var(--text); }
	.cut { width: 190px; flex: none; }
	.end { display: flex; justify-content: flex-end; width: 104px; flex: none; }
	.end .hb-btn { margin-inline-end: -15px; }
	.ctl { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 8px 10px; max-width: 60%; color: var(--text-muted); font: 400 var(--fs-2)/1.3 var(--font-ui); }
	.ctl :global(:is(select, input[type='number'])) { min-height: 42px; padding: 0 12px; border: 0; border-radius: var(--r-b); background: var(--surface-2); color: var(--text); font: 400 var(--fs-3)/1.2 var(--font-ui); }
	.ctl :global(select) { max-width: 100%; text-overflow: ellipsis; }
	.ctl :global(input[type='number']) { width: 92px; }
	.ctl :global(:is(select, input):focus-visible) { outline: none; box-shadow: var(--focus-ring); }
	.tick { display: inline-flex; align-items: center; gap: 10px; min-height: 40px; color: var(--text); cursor: pointer; }
	.tick input { width: 20px; height: 20px; accent-color: var(--accent); }
	.save { position: sticky; bottom: 16px; z-index: 5; display: flex; align-items: center; gap: 8px; padding: 10px 12px 10px 20px; border-radius: var(--r-c); background: var(--surface-3); }
	.save span { flex: 1; min-width: 0; font: 400 var(--fs-3)/1.3 var(--font-ui); }
	.notes { margin: 0; color: var(--text-muted); font: 400 var(--fs-2)/1.5 var(--font-ui); }
	.notes ul { margin: 6px 0 0; padding-inline-start: 18px; }
	@media (max-width: 767px) {
		.nights { grid-template-columns: minmax(0, 1fr); gap: 18px; padding: 16px; }
		ol { gap: 6px; }
		.amt { display: none; }
		.box { height: 72px; }
		.hb-row { flex-wrap: wrap; }
		.hb-row .g { flex: 1 1 100%; }
		.cut { flex: 1; width: auto; }
		.ctl { justify-content: flex-start; max-width: 100%; min-width: 0; }
		.hb-note { flex-wrap: wrap; }
		.hb-note > span { flex-basis: calc(100% - 40px); }
		.hb-note .hb-btn { flex: 1 1 100%; }
		.save { bottom: 84px; }
	}
</style>
