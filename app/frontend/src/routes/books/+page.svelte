<!-- Harbor: the Books place (Ben 2026-11-30: between Music and Manga in the side menu). Books and audiobooks are built later; this page says so. -->
<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import { to } from '#lib/core/paths.ts';
</script>

<svelte:head><title>Books · Harbor</title></svelte:head>

<section class="books" data-testid="harbor-books">
	<h1>Books</h1>
	<div class="empty">
		<span class="ic"><Icon name="library" size={26} /></span>
		<h2>Books and audiobooks are coming</h2>
		<p>This is where e-books and audiobooks will live, next to Music and Manga. Nothing is here yet.</p>
		<a class="btn" href={to('/library?kind=manga')}>Open Manga</a>
	</div>
</section>

<style>
	.books { max-width: 1480px; margin: 0 auto; display: flex; flex-direction: column; gap: 20px; }
	h1 { margin: 6px 0 0; font: 600 28px/1.2 var(--font-ui); }
	.empty { display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 56px 24px; text-align: center; background: var(--surface-1); border: 1px solid var(--line); border-radius: 12px; }
	.ic { width: 52px; height: 52px; display: grid; place-items: center; border-radius: 12px; background: color-mix(in srgb, var(--sea-books) 18%, transparent); color: var(--sea-books); }
	h2 { margin: 6px 0 0; font: 600 18px/1.3 var(--font-ui); }
	p { margin: 0; max-width: 34rem; color: var(--text-muted); font-size: 14.5px; }
	.btn { margin-top: 8px; display: inline-flex; align-items: center; height: 36px; padding: 0 16px; border-radius: 8px; border: 1px solid var(--line-strong); background: var(--surface-2); color: var(--text); text-decoration: none; font: 500 14px/1 var(--font-ui); }
	.btn:hover { background: var(--surface-3); }
	.btn:focus-visible { outline: none; box-shadow: var(--focus-ring); }
</style>
