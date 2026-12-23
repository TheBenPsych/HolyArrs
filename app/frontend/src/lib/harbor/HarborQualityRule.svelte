<!-- Harbor's plain quality rule (redesign 3, part 5): "What to prefer" as
     Prefer / Fine / Avoid / Never (TRaSH Guides' scores stay underneath), and
     "Size and upgrades" with "Upgrade when a better copy shows up" and "Stop
     upgrading at". It edits the same rule as the cards under it, so Save and
     Discard cover both. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '#lib/core/api.ts';
	import { neverChoices, stepLabel, traitLabel, type SizeFields } from '#lib/downloads/index.ts';
	import type { OwnTrait, PickRulesBody } from '#lib/downloads/index.ts';
	import { WANTS, allowedBest, fourKOn, setUpgrades, setWant, shownTraits, upgradesOn, wantOf, type Want } from './quality-rule.ts';

	let { body, size, kinds, mine = [], disabled = false, synced = false }: { body: PickRulesBody; size: SizeFields; kinds: string[]; mine?: OwnTrait[]; disabled?: boolean; synced?: boolean } = $props();

	let holding = $state(7);
	onMount(() => {
		api.get<{ holding_days?: number }>('/settings/files').then(
			(f) => (holding = f.holding_days ?? 7),
			() => {}
		);
	});

	const shown = $derived(shownTraits(body));
	const more = $derived(neverChoices(kinds, mine).filter((t) => !shown.includes(t)));
	const best = $derived(allowedBest(body));
	const upgrades = $derived(upgradesOn(body));
	const music = $derived(kinds.includes('music') || kinds.includes('album'));
	let adding = $state('');
	function add(t: string) {
		if (!t) return;
		setWant(body, t, 'prefer');
		adding = '';
	}
</script>

<div class="hqr" data-testid="harbor-quality-rule">
	<section class="qcard">
		<h3>Size and upgrades</h3>
		{#if !music}
			<label class="pref">
				<span>Biggest size <span class="muted">(GB for each hour of video; empty means no limit)</span></span>
				<input class="num" type="number" min="0" step="0.5" inputmode="decimal" {disabled} value={size.max} oninput={(e) => (size.max = e.currentTarget.value === '' ? '' : Number(e.currentTarget.value))} placeholder="No limit" />
			</label>
		{/if}
		<div class="pref">
			<span id="hqr-up">Upgrade when a better copy shows up</span>
			<button type="button" role="switch" class="sw" aria-checked={upgrades} aria-labelledby="hqr-up" disabled={disabled || best.length < 2} onclick={() => setUpgrades(body, !upgrades)}><i></i></button>
		</div>
		{#if upgrades}
			<label class="pref">
				<span>Stop upgrading at</span>
				<select {disabled} bind:value={body.good_enough_at}>
					{#each best.slice(0, -1) as q (q)}<option value={q}>{stepLabel(q)}</option>{/each}
				</select>
			</label>
		{/if}
		<p class="note muted">{upgrades ? `When a better copy arrives, the old one goes to the recycle bin for ${holding} ${holding === 1 ? 'day' : 'days'}.` : 'The first good copy stays; Harbor does not look for better ones.'}{!music && !fourKOn(body) ? ' 4K is off in this rule.' : ''}</p>
	</section>

	<section class="qcard">
		<h3>What to prefer <span class="muted">{synced ? 'TRaSH Guides scores, in plain words' : 'in plain words'}</span></h3>
		{#each shown as t (t)}
			{@const w = wantOf(body, t)}
			<div class="pref">
				<span class="tn">{traitLabel(t, mine)}</span>
				<span class="seg" role="radiogroup" aria-label={traitLabel(t, mine)}>
					{#each WANTS as [v, l] (v)}
						<button type="button" role="radio" aria-checked={w === v} class:on={w === v} class={v} {disabled} onclick={() => setWant(body, t, v as Want)}>{l}</button>
					{/each}
				</span>
			</div>
		{:else}
			<p class="note muted">Nothing is preferred or avoided yet; every copy in the allowed qualities is fine.</p>
		{/each}
		{#if more.length && !disabled}
			<label class="pref add">
				<span class="muted">Add something to prefer or avoid</span>
				<select bind:value={adding} onchange={() => add(adding)}>
					<option value="">Choose…</option>
					{#each more as t (t)}<option value={t}>{traitLabel(t, mine)}</option>{/each}
				</select>
			</label>
		{/if}
	</section>
</div>

<style>
	.hqr { grid-column: 1 / -1; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.3fr); gap: 22px; align-items: start; }
	.qcard { background: var(--surface-1); border: 1px solid var(--line); border-radius: var(--r-c); overflow: hidden; }
	h3 { display: flex; align-items: baseline; gap: 10px; flex-wrap: wrap; margin: 0; padding: 14px 16px; border-bottom: 1px solid var(--line); font: 600 var(--fs-3)/1.2 var(--font-ui); }
	h3 .muted { font-weight: 400; font-size: var(--fs-2); }
	.muted { color: var(--text-muted); }
	.pref { display: flex; align-items: center; gap: 12px; padding: 11px 16px; border-top: 1px solid var(--line); font-size: var(--fs-2); }
	h3 + .pref { border-top: 0; }
	.pref > span:first-child { flex: 1; min-width: 0; }
	.pref .muted { font-size: var(--fs-1); }
	.tn { overflow: hidden; text-overflow: ellipsis; }
	.note { margin: 0; padding: 11px 16px; border-top: 1px solid var(--line); font-size: var(--fs-2); line-height: 1.45; }
	select, .num { height: 34px; padding: 0 10px; border-radius: var(--r-b); border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); font: 400 var(--fs-2)/1 var(--font-ui); max-width: 200px; }
	.num { width: 110px; }
	.sw { position: relative; flex: none; width: 44px; height: 26px; border-radius: var(--r-c); border: 0; background: var(--line-strong); cursor: pointer; padding: 0; }
	.sw i { position: absolute; top: 3px; left: 3px; width: 20px; height: 20px; border-radius: 50%; background: #fff; transition: transform var(--speed-out) ease; }
	.sw[aria-checked='true'] { background: var(--accent); }
	.sw[aria-checked='true'] i { transform: translateX(18px); }
	.sw:disabled { opacity: 0.5; cursor: default; }
	.seg { display: inline-flex; flex: none; gap: 2px; padding: 2px; border: 1px solid var(--line-strong); border-radius: var(--r-b); }
	.seg button { height: 28px; padding: 0 10px; border: 0; border-radius: var(--r-s); background: none; color: var(--text-muted); font: 500 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	.seg button:disabled { cursor: default; }
	.seg button.on { background: var(--surface-3); color: var(--text); }
	.seg button.on.prefer { background: color-mix(in srgb, var(--ok) 22%, transparent); color: var(--ok); }
	.seg button.on.avoid { background: color-mix(in srgb, var(--wait) 22%, transparent); color: var(--wait); }
	.seg button.on.never { background: color-mix(in srgb, var(--fail) 22%, transparent); color: var(--fail); }
	.sw:focus-visible, .seg button:focus-visible, select:focus-visible, .num:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	@media (max-width: 900px) {
		.hqr { grid-template-columns: minmax(0, 1fr); }
	}
	@media (max-width: 520px) {
		.pref { flex-wrap: wrap; }
		.seg { width: 100%; }
		.seg button { flex: 1; }
	}
</style>
