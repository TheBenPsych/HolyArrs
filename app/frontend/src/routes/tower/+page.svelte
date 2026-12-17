<!-- Harbor: the Tower. The main page (no ?tab, or ?tab=health) is the
     redesign 3 Tower page (lib/harbor/HarborTowerPage.svelte); Jobs,
     Downloads, Rules and Shrinker stay on the older page (HarborTower). -->
<script lang="ts">
	import { page } from '$app/state';
	import { HarborDrops, HarborIssues, HarborStats, HarborSwitchover, HarborTower, HarborTowerPage } from '#lib/harbor/index.ts';

	const tab = $derived(page.url.searchParams.get('tab'));
</script>

<svelte:head><title>Tower · HolyArrs</title></svelte:head>

{#if !tab || tab === 'health'}
	<HarborTowerPage />
{:else if tab === 'issues'}
	<HarborIssues />
{:else if tab === 'stats'}
	<HarborStats />
{:else if tab === 'switchover'}
	<HarborSwitchover />
{:else if tab === 'drops'}
	<HarborDrops />
{:else}
	<HarborTower />
{/if}
