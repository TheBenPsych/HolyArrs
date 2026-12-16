<script lang="ts">
	// One centred empty card for every Harbor page (Harbor finish H7).
	import type { Snippet } from 'svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';

	let { icon, children, action }: { icon: IconName; children: Snippet; action?: Snippet } = $props();
</script>

<div class="hp-empty" data-testid="harbor-empty">
	<span class="hp-empty-ico" aria-hidden="true"><Icon name={icon} size={22} /></span>
	<p>{@render children()}</p>
	{#if action}{@render action()}{/if}
</div>
