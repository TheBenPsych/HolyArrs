// Harbor: "What changed" with Undo, and all settings as one file (redesign 3,
// part 5; Ben said yes to both on 30 Nov 2026). Plain logic only.
import type { EventRecord } from '#lib/core/types.ts';

export interface ChangeView {
	id: number;
	at: string;
	who: string;
	path: string;
	changes: { key: string; old: string; new: string }[];
	/** The page as it was, when it holds no keys or passwords. */
	before: Record<string, unknown> | null;
	/** Undo is offered only on the newest change of each page, so it never wipes a later change. */
	undo: boolean;
}

/** changeViews reads settings_changed Events (newest first) into rows for What changed. */
export function changeViews(events: EventRecord[]): ChangeView[] {
	const seen = new Set<string>();
	return events.map((e) => {
		const d = (e.Data ?? {}) as Record<string, unknown>;
		const path = typeof d.path === 'string' ? d.path : '';
		const changes = Array.isArray(d.changes) ? (d.changes as ChangeView['changes']).filter((c) => c && typeof c.key === 'string') : [];
		const before = d.before && typeof d.before === 'object' ? (d.before as Record<string, unknown>) : null;
		const newest = !!path && !seen.has(path);
		if (path) seen.add(path);
		return { id: e.ID, at: e.At, who: e.actor_name || 'Harbor', path, changes, before, undo: newest && !!before && e.Kind === 'settings_changed' };
	});
}

/** keyWords turns "search.max_age_days" into "Search › max age days". */
export function keyWords(key: string): string {
	return key
		.split('.')
		.map((p, i) => {
			const w = p.replace(/_/g, ' ');
			return i === 0 ? w.charAt(0).toUpperCase() + w.slice(1) : w;
		})
		.join(' › ');
}

/** The settings pages that go in the one file. Keys, tokens, passwords and the web address base stay out. */
export const FILE_PAGES = [
	'/settings/alerts',
	'/settings/asks',
	'/settings/default-tracks',
	'/settings/downloaders',
	'/settings/files',
	'/settings/hands-off',
	'/settings/health',
	'/settings/import-folders',
	'/settings/metadata',
	'/settings/music',
	'/settings/naming',
	'/settings/plex-labels',
	'/settings/release-gate',
	'/settings/search',
	'/settings/shows',
	'/settings/side-files',
	'/settings/subtitles',
	'/settings/subtitles/translator',
	'/settings/title-defaults',
	'/settings/watch-history'
] as const;

export interface SettingsFile {
	harbor_settings: 1;
	saved_at: string;
	pages: Record<string, unknown>;
	quality_rules: { name: string; body: unknown }[];
}

/** readSettingsFile checks a file is one of Harbor's settings files; null when it is not. */
export function readSettingsFile(text: string): SettingsFile | null {
	try {
		const v = JSON.parse(text) as Partial<SettingsFile>;
		if (v?.harbor_settings !== 1 || typeof v.pages !== 'object' || !v.pages) return null;
		return { harbor_settings: 1, saved_at: String(v.saved_at ?? ''), pages: v.pages, quality_rules: Array.isArray(v.quality_rules) ? v.quality_rules : [] };
	} catch {
		return null;
	}
}

/** "harbor-settings-2026-12-01.json" */
export function settingsFileName(now: Date): string {
	const p = (n: number) => String(n).padStart(2, '0');
	return `harbor-settings-${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}.json`;
}
