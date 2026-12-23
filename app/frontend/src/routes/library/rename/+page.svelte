<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { RenamePreview, LibraryToolPage } from '#lib/mediafiles/index.ts';
	import { to } from '#lib/core/paths.ts';
	import { session } from '#lib/core/session.svelte.ts';
	import { t } from '#lib/core/i18n/i18n.svelte.ts';

	let changeCount = $state(0);
	let applying = $state(false);
	let preview = $state<RenamePreview | null>(null);
	const many = $derived(changeCount === 1 ? 'One' : 'Many');
</script>

<svelte:head><title>{t('library.rename.title')} · HolyArrs</title></svelte:head>

<!-- Harbor: the page's name says how many files, and its button does all of them. -->
<LibraryToolPage title={changeCount ? t(`mediafiles.rename.gets${many}`, { n: changeCount }) : t('library.rename.title')} count={changeCount ? 'Nothing changes until you press the button' : ''}>
	{#snippet bar()}
		{#if session.can('settings')}<a class="hb-btn" href={to('/settings/naming')}>{t('library.rename.naming')}</a>{/if}
		{#if changeCount}<Button variant="primary" busy={applying} onclick={() => void preview?.apply()} data-testid="rename-all">{t(`mediafiles.rename.button${many}`, { n: changeCount })}</Button>{/if}
	{/snippet}

	<RenamePreview bind:this={preview} page headed bind:changeCount bind:applying />
</LibraryToolPage>
