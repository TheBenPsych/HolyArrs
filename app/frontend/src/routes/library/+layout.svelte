<!-- Harbor: the Library's tool pages (Stats, Import, Rename and so on) hand their name and buttons to the same page top every Harbor page has. -->
<script lang="ts">
	import { page } from '$app/state';
	import { appPath } from '#lib/core/paths.ts';
	import { hostHead } from '#lib/ui/head-host.svelte.ts';
	import { HarborTitle } from '#lib/harbor/index.ts';

	let { children } = $props();
	const head = hostHead();
	/** Library numbers is a page of its own; the other tools are one step below the Library. */
	const tab = $derived(appPath(page.url.pathname) === '/library/stats');
</script>

{#if head.title}<HarborTitle title={head.title} sub={head.sub} actions={head.actions ?? undefined} back={tab ? undefined : { href: '/library', name: 'Library' }} />{/if}
{@render children()}
