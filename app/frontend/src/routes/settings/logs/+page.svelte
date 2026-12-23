<!-- Logs, in Settings with the rest of what is about Angler itself. The same view is a tab of Health checks. -->
<script lang="ts">
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import { LogsView } from '#lib/health/index.ts';
</script>

<svelte:head><title>{t('health.sections.tabLogs')} · HolyArrs</title></svelte:head>

<PageHeader title={t('health.sections.tabLogs')} />
<LogsView />
