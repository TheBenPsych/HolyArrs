<!-- Harbor: the Tower. The main page (no ?tab, or ?tab=health) is the
     redesign 3 Tower page (lib/harbor/HarborTowerPage.svelte); Jobs,
     Downloads, Rules and Shrinker stay on the older page (HarborTower). -->
<script lang="ts">
	import { page } from '$app/state';
	import { HarborTower, HarborTowerPage } from '#lib/harbor/index.ts';

	const tab = $derived(page.url.searchParams.get('tab'));
</script>

<svelte:head><title>Tower · HolyArrs</title></svelte:head>

{#if !tab || tab === 'health'}
	<HarborTowerPage />
{:else}
	<HarborTower />
{/if}
