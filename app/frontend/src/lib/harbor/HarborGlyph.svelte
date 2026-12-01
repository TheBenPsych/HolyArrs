<!-- Harbor's two search pictures (redesign 3): a wand for "Get it for me"
     (Harbor finds the best copy by itself) and a hand for "Choose a copy"
     (you pick one by hand). Drawn like HolyArrs's own icons. -->
<script lang="ts">
	let { name, size = 16 }: { name: 'wand' | 'hand'; size?: number } = $props();
</script>

<svg class="icon" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	{#if name === 'wand'}
		<path d="M4 20 14.5 9.5" /><path d="m13 8 3 3" /><path d="M17 3v3M15.5 4.5h3M20 8v2M19 9h2M10 4v1.6M9.2 4.8h1.6" />
	{:else}
		<path d="M8 13V6.5a1.5 1.5 0 0 1 3 0V12" /><path d="M11 11V4.5a1.5 1.5 0 0 1 3 0V11" /><path d="M14 11V6a1.5 1.5 0 0 1 3 0v5" /><path d="M17 10a1.5 1.5 0 0 1 3 0v4a7 7 0 0 1-7 7h-1.2a6 6 0 0 1-4.7-2.3L4.4 15.6a1.6 1.6 0 0 1 2.4-2.1L8 14.7" />
	{/if}
</svg>
