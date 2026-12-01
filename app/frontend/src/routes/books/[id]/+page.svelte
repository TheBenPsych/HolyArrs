<!-- Harbor: one book, both formats (lib/harbor/HarborBook.svelte). -->
<script lang="ts">
	import { page } from '$app/state';
	import { HarborBook } from '#lib/harbor/index.ts';

	const id = $derived(page.params.id ?? '');
</script>

<svelte:head><title>Book · Harbor</title></svelte:head>
{#key id}<HarborBook {id} />{/key}
