<!-- Harbor's "you can still undo this" bar (redesign 4, R4, picked by Ben
     2026-12-21). It sits at the bottom of the screen for six seconds after a
     choice; a thin line shows the time left and stops while you point at it.
     Turning a request down also offers "Say why". See say.svelte.ts. -->
<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { SAY_MS, finishSaying, holdSaying, saying, undoSaying } from './say.svelte.ts';

	let asking = $state(false);
	let reason = $state('');
	let box = $state<HTMLInputElement>();
	const now = $derived(saying.now);

	$effect(() => {
		void now?.id;
		asking = false;
		reason = '';
	});

	async function why() {
		asking = true;
		holdSaying(true);
		await tick();
		box?.focus();
	}
	const rest = () => holdSaying(true);
	const go = () => void (asking || holdSaying(false));

	// A hidden tab may never come back: send the choice while it still can be.
	onMount(() => {
		const gone = () => document.visibilityState === 'hidden' && finishSaying(reason.trim());
		const close = () => finishSaying(reason.trim());
		document.addEventListener('visibilitychange', gone);
		window.addEventListener('pagehide', close);
		return () => {
			document.removeEventListener('visibilitychange', gone);
			window.removeEventListener('pagehide', close);
		};
	});
</script>

<div class="say-spot" aria-live="polite">
	{#if now}
		{#key now.id}
			<div class="say" role="status" onpointerenter={rest} onpointerleave={go} onfocusin={rest} onfocusout={go} data-testid="harbor-say">
				{#if asking}
					<form onsubmit={(e) => (e.preventDefault(), finishSaying(reason.trim()))}>
						<input bind:this={box} bind:value={reason} maxlength="200" placeholder="Why not? They will see this" aria-label="Why not" />
						<button type="submit">Send</button>
					</form>
				{:else}
					<span class="w">{now.text}</span>
					{#if now.why}<button type="button" onclick={() => void why()}>Say why</button>{/if}
				{/if}
				{#if now.undo}<button type="button" onclick={undoSaying} data-testid="harbor-undo">Undo</button>{/if}
				<i class:held={saying.held} style:animation-duration="{SAY_MS}ms"></i>
			</div>
		{/key}
	{/if}
</div>

<style>
	.say-spot { position: fixed; inset-inline: 0; bottom: calc(24px + env(safe-area-inset-bottom)); z-index: 70; display: grid; justify-items: center; padding: 0 14px; pointer-events: none; }
	.say { position: relative; display: flex; align-items: center; gap: 8px; max-width: 100%; padding: 8px 8px 8px 18px; overflow: hidden; border-radius: var(--r-c); background: var(--text); color: var(--bg); box-shadow: var(--shadow-lift); font: 400 var(--fs-2)/1.35 var(--font-ui); pointer-events: auto; animation: say-in var(--speed-in) ease-out; }
	.w { min-width: 0; padding-inline-end: 8px; overflow: hidden; text-overflow: ellipsis; display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; }
	form { display: flex; gap: 8px; flex: 1 1 260px; min-width: 0; }
	input { flex: 1; min-width: 0; height: 40px; padding: 0 12px; border: 0; border-radius: var(--r-b); background: color-mix(in srgb, var(--bg) 12%, transparent); color: inherit; font: inherit; }
	input::placeholder { color: inherit; opacity: 0.7; }
	button { flex: none; min-height: 40px; padding: 0 14px; border: 0; border-radius: var(--r-b); background: color-mix(in srgb, var(--bg) 14%, transparent); color: inherit; font: 600 var(--fs-2)/1 var(--font-ui); cursor: pointer; }
	button:hover { background: color-mix(in srgb, var(--bg) 24%, transparent); }
	button:focus-visible, input:focus-visible { outline: 2px solid var(--accent); outline-offset: 1px; box-shadow: none; }
	i { position: absolute; inset-inline: 0; bottom: 0; height: 3px; background: var(--accent); transform-origin: left; animation-name: say-run; animation-timing-function: linear; animation-fill-mode: forwards; }
	i.held { animation-play-state: paused; }
	@keyframes say-in { from { opacity: 0; transform: translateY(10px); } }
	@keyframes say-run { to { transform: scaleX(0); } }
	@media (max-width: 767px) { .say-spot { bottom: calc(var(--tabbar) + 16px + env(safe-area-inset-bottom)); } }
	@media (prefers-reduced-motion: reduce) { .say { animation: none; } }
</style>
