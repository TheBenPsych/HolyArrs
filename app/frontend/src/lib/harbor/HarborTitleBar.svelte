<!-- The window title bar for Harbor's retro themes (Harbor 95 and Harbor
     Glass, Ben 2026-12-01): "Harbor - <page>" across the top of the page with
     the three window buttons drawn on the right. Only drawn while one of
     those themes is on; the buttons are pictures, not controls. -->
<script lang="ts">
	let { title }: { title: string } = $props();
</script>

<div class="harbor-titlebar" aria-hidden="true">
	<span class="mk"></span><span class="t">Harbor - {title}</span>
	<span class="wb min"></span><span class="wb max"></span><span class="wb close"></span>
</div>

<style>
	.harbor-titlebar { display: none; }
	:global(html[data-skin]) .harbor-titlebar { display: flex; align-items: center; gap: 6px; }
	.t { flex: 1; min-width: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
	.mk { width: 16px; height: 16px; flex: none; }
	.wb { flex: none; display: grid; place-items: center; }
</style>
