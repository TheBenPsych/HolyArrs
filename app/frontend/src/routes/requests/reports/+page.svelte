<!-- Harbor: Reported problems in Angler's look. HolyArrs's own page stays at ?old=1. -->
<script lang="ts">
	import { page } from '$app/state';
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import { HarborReports } from '#lib/harbor/index.ts';
	import { ReportsList } from '#lib/requests/index.ts';
	const old = $derived(page.url.searchParams.get('old') === '1');
</script>

<svelte:head>{#if old}<title>{t('requests.reports.pageTitle')}</title>{:else}<title>Reported problems · Angler</title>{/if}</svelte:head>

{#if old}
	<ReportsList />
{:else}
	<HarborReports />
{/if}
