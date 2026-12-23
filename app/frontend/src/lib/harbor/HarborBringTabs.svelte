<!-- The three ways to bring files in, as tabs under one page name: put them in
     a Drop folder, read a whole library, or pick files by hand. Each is a page
     with its own address, so old links still open the right one. -->
<script lang="ts">
	import { to } from '#lib/core/paths.ts';

	let { on }: { on: 'drops' | 'whole' | 'hand' } = $props();
	const TABS = [
		{ id: 'drops', name: 'Drop folders', href: '/tower?tab=drops' },
		{ id: 'whole', name: 'A whole library', href: '/library/import' },
		{ id: 'hand', name: 'By hand', href: '/library/import-files' }
	] as const;
</script>

<nav class="hb-tabs" aria-label="Ways to bring files in" data-testid="harbor-bring-tabs">
	{#each TABS as t (t.id)}<a href={to(t.href)} aria-current={on === t.id ? 'page' : undefined}>{t.name}</a>{/each}
</nav>

<style>
	.hb-tabs { margin-bottom: 20px; }
</style>
