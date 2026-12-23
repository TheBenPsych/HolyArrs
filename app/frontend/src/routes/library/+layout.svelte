<!-- Harbor: the Library's tool pages (Library numbers, Bring in files, Rename and so on) hand their name and buttons to the same page top every Harbor page has. -->
<script lang="ts">
	import { page } from '$app/state';
	import { appPath } from '#lib/core/paths.ts';
	import { hostHead } from '#lib/ui/head-host.svelte.ts';
	import { HarborBringTabs, HarborTitle } from '#lib/harbor/index.ts';

	let { children } = $props();
	const head = hostHead();
	const path = $derived(appPath(page.url.pathname));
	/** Pages the menu names stand on their own; the other tools are one step below the Library. */
	const own = $derived(['/library/stats', '/library/rename', '/library/import', '/library/import-files'].includes(path));
	const bring = $derived(path === '/library/import' ? 'whole' : path === '/library/import-files' ? 'hand' : null);
</script>

{#if head.title}<HarborTitle title={bring ? 'Bring in files' : head.title} sub={head.sub} actions={head.actions ?? undefined} back={own ? undefined : { href: '/library', name: 'Library' }} />{/if}
{#if head.title && bring}<HarborBringTabs on={bring} />{/if}
{@render children()}
