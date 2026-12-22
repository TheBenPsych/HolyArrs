<!-- The Add-ons page's tabs: Plugins (/add-ons), Themes, Languages and Indexers. Links, so each tab has its own address. -->
<script lang="ts">
	import { page } from '$app/state';
	import './harbor-addons.css'; // Harbor
	import { HarborTitle } from '#lib/harbor/index.ts'; // Harbor: the page's name above Tower's tabs; these four are the small choice under them
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import { partOff } from '#lib/mediafiles/index.ts';
	import { to, appPath } from '#lib/core/paths.ts';

	const path = $derived(appPath(page.url.pathname));
	const tabs = $derived([
		{ href: '/add-ons', label: t('plugins.tabPlugins') },
		{ href: '/add-ons/themes', label: t('accounts.theme.themesTitle') },
		{ href: '/add-ons/languages', label: t('plugins.languages') },
		...(partOff('sources') ? [] : [{ href: '/add-ons/indexers', label: t('core.settings.sources.label') }])
	]);
</script>

<HarborTitle title={t('plugins.title')} sub="Small extras for Harbor. Nothing runs until you add it." />
<nav class="hb-seg kinds" aria-label={t('plugins.title')} data-testid="addons-tabs">
	{#each tabs as tab (tab.href)}
		<a href={to(tab.href)} aria-current={path === tab.href ? 'page' : undefined}>{tab.label}</a>
	{/each}
</nav>

<style>
	.kinds { width: fit-content; max-width: 100%; margin: 16px 0 18px; overflow-x: auto; scrollbar-width: none; }
</style>
