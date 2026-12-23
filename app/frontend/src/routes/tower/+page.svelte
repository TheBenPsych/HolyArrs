<!-- Harbor: the Tower and its tabs . Each tab is its own
     page in lib/harbor. The old Downloads tab leads to the Downloads page. -->
<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { HarborDrops, HarborIssues, HarborJobs, HarborRules, HarborShrinker, HarborStats, HarborSwitchover, HarborTowerPage, HarborWatching } from '#lib/harbor/index.ts';

	const tab = $derived(page.url.searchParams.get('tab'));
	const canSee = $derived(session.can('settings') || session.can('manage_library'));
	$effect(() => {
		if (tab === 'downloads') void goto(to('/downloads'), { replaceState: true });
	});
</script>

<svelte:head><title>Tower · HolyArrs</title></svelte:head>

{#if !canSee}
	<div class="hb-empty"><b>Tower</b>Only people who look after Angler can open this page.</div>
{:else if tab === 'issues'}
	<HarborIssues />
{:else if tab === 'watching'}
	<HarborWatching />
{:else if tab === 'stats'}
	<HarborStats />
{:else if tab === 'jobs'}
	<HarborJobs />
{:else if tab === 'shrinker'}
	<HarborShrinker />
{:else if tab === 'rules'}
	<HarborRules />
{:else if tab === 'switchover'}
	<HarborSwitchover />
{:else if tab === 'drops'}
	<HarborDrops />
{:else if tab !== 'downloads'}
	<HarborTowerPage />
{/if}
