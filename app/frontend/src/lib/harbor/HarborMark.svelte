<!-- Angler's mark, "Rod and line" (picked by Ben): a bent rod, its line and the
     lure. The rod takes the colour of the words around it, the lure the
     accent. static/brand holds the same drawing for icons and the browser tab. -->
<script lang="ts">
	let { size = 40 }: { size?: number } = $props();
</script>

<svg class="mk" width={size} height={size} viewBox="0 0 100 100" fill="none" aria-hidden="true">
	<path d="M16 88C21 50 40 21 77 15" stroke="currentColor" stroke-width="13" stroke-linecap="round" />
	<path d="M77 15V60" stroke="currentColor" stroke-width="5.5" />
	<circle cx="77" cy="71" r="13" fill="var(--accent)" />
</svg>

<style>
	.mk { display: block; flex: none; }
</style>
