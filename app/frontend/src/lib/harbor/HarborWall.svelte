<!-- Covers side by side (redesign 4, batch 5): an artist's albums, the books on
     the shelf. Each fills with colour as far as it is here, with its name and
     one line under it that says who it is by, or what needs saying. -->
<script module lang="ts">
	import type { IconName } from '#lib/ui/Icon.svelte';

	export interface WallItem {
		key: string | number;
		href: string;
		name: string;
		src?: string;
		tide?: { p: number | null; dim: boolean; still: boolean };
		text?: string;
		tone?: string;
		/** Small signs at the end of the line, each with the words it stands for. */
		signs?: { icon: IconName; label: string }[];
		/** Left out on purpose: drawn faint. */
		out?: boolean;
	}
</script>

<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import HarborTide from './HarborTide.svelte';

	let { items, square = false, testid, itemid }: { items: WallItem[]; square?: boolean; testid?: string; itemid?: string } = $props();
</script>

<div class="covers" class:square data-testid={testid}>
	{#each items as i (i.key)}
		<a class="cov" class:out={i.out} href={i.href} data-testid={itemid}>
			<HarborTide src={i.src} name={i.name} progress={i.tide?.p ?? null} dim={i.tide?.dim} still {square} width={190} />
			<b dir="auto">{i.name}</b>
			{#if i.text || i.signs?.length}<small class={i.tone}><span>{i.text}</span>{#each i.signs ?? [] as s (s.label)}<span class="sign" role="img" aria-label={s.label} title={s.label}><Icon name={s.icon} size={14} /></span>{/each}</small>{/if}
		</a>
	{/each}
</div>

<style>
	.covers { display: grid; grid-template-columns: repeat(auto-fill, minmax(122px, 1fr)); gap: 24px 16px; }
	.square { grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); gap: 24px 16px; }
	.cov { display: block; min-width: 0; border-radius: var(--r-cover); color: inherit; text-decoration: none; content-visibility: auto; contain-intrinsic-size: auto 250px; }
	.cov.out { opacity: 0.55; }
	.cov b { display: -webkit-box; margin-top: 9px; overflow: hidden; font: 500 var(--fs-2)/1.35 var(--font-ui); overflow-wrap: anywhere; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; }
	.cov small { display: flex; align-items: center; gap: 6px; margin-top: 2px; color: var(--text-muted); font: 400 var(--fs-2)/1.4 var(--font-ui); }
	.cov small > span:first-child { flex: 0 1 auto; min-width: 0; margin-inline-end: auto; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.cov .sign { flex: none; display: grid; }
	.cov:hover b { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 3px; }
	.cov:focus-visible { outline: none; box-shadow: var(--focus-ring); }
	.cov .here { color: var(--accent-text); }
	.cov .wait { color: var(--wait-text); }
	.cov .bad { color: var(--fail-text); }
	.cov :is(.here, .wait, .bad) .sign { color: var(--text-muted); }
	@media (max-width: 767px) {
		.covers { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 20px 12px; }
		.square { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px 14px; }
		.cov { contain-intrinsic-size: auto 220px; }
		/* The words get the whole line, the small signs go under them. */
		.cov small { flex-wrap: wrap; }
		.cov small > span:first-child { flex-basis: 100%; }
	}
</style>
