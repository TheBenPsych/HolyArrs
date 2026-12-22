// Harbor's subtitle manager (redesign 3, part 2 follow-up; Ben picked every
// screen on 2026-11-30). Types for the /api/v1/harbor/subtitles answers and
// the plain-words helpers the Subtitles tab, Choose subtitles, Fix the timing
// and the Subtitles page share. Pure, so it is testable without a browser.

import type { Candidate, SubtitleRow, Want } from '#lib/subtitles/index.ts';

export type { Want };

/** One episode (or the movie) on a title's Subtitles tab. */
export interface TabFile {
	file_id: number;
	item_id: number;
	season?: number;
	episode?: number;
	name: string;
	version?: string;
	wants: Want[];
	subtitles: SubtitleRow[];
	missing: SubtitleRow[];
}

export interface PageRow {
	file_id: number;
	subtitle_id?: number;
	title_id: number;
	title: string;
	kind: string;
	anime?: boolean;
	art?: string;
	season?: number;
	episode?: number;
	language: string;
	forced?: boolean;
	hearing_impaired?: boolean;
	why: string;
	site?: string;
	at?: string;
	by_itself?: boolean;
	reported?: string;
}

export interface TabAnswer {
	title_id: number;
	kind: string;
	files: TabFile[];
	watch_only: boolean;
	listens: boolean;
	reports: PageRow[];
}

export interface Stats {
	files: number;
	have_english: number;
	missing: number;
	timing_month: number;
	timing_self: number;
	turned_down: number;
	reported: number;
	look_hours: number;
	watch_only: boolean;
	listens: boolean;
	translates: boolean;
	arrived_today: number;
	broken_sites?: BrokenSite[];
}

export interface BrokenSite {
	id: number;
	name: string;
	reason: string;
	words: string;
}

export interface Option extends Candidate {
	why: string;
	tone: 'good' | 'ok' | 'bad';
	pick: boolean;
	passes: boolean;
	release?: string;
}

export interface WantOptions {
	want: Want;
	result: string;
	options: Option[];
}

export interface Choices {
	file_id: number;
	wants: WantOptions[];
	sites_asked: string[];
	sites_with_some: number;
	pass_mark: number;
	watch_only: boolean;
	copy: string;
}

export interface Preview {
	lines: { at_ms: number; text: string }[];
	count: number;
	ends_ms: number;
	video_ms?: number;
	fit?: string;
}

export interface VoiceMatch {
	fix: { offset_ms: number; from_fps?: number; to_fps?: number };
	sure: boolean;
	fits: boolean;
	agree: number;
	words: string;
	view?: { start_ms: number; speech: number[]; lines: number[]; fixed: number[]; line: string; line_at: number; picture?: string };
}

export type PageTab = 'needs' | 'added' | 'timing' | 'turned';
export const PAGE_TABS: { id: PageTab; label: string }[] = [
	{ id: 'needs', label: 'Needs subtitles' },
	{ id: 'added', label: 'Recently added' },
	{ id: 'timing', label: 'Timing fixed' },
	{ id: 'turned', label: 'Turned down' }
];
export function readPageTab(v: string | null): PageTab {
	return PAGE_TABS.some((t) => t.id === v) ? (v as PageTab) : 'needs';
}

const LANG: Record<string, string> = {
	en: 'English', es: 'Spanish', fr: 'French', de: 'German', it: 'Italian', pt: 'Portuguese', 'pt-br': 'Portuguese (Brazil)', ja: 'Japanese',
	ko: 'Korean', zh: 'Chinese', nl: 'Dutch', sv: 'Swedish', no: 'Norwegian', da: 'Danish', fi: 'Finnish', pl: 'Polish', ru: 'Russian', ar: 'Arabic', hi: 'Hindi', tr: 'Turkish'
};
/** A language's English name: en gives English. */
export function langWord(code: string): string {
	const c = code.toLowerCase();
	return LANG[c] ?? LANG[c.split('-')[0]] ?? code.toUpperCase();
}
/** The short mark on a chip: EN, EN forced, PT-BR. */
export function chipWord(s: { language: string; forced?: boolean; hearing_impaired?: boolean }): string {
	return s.language.toUpperCase() + (s.forced ? ' forced' : s.hearing_impaired ? ' HI' : '');
}

export type ChipKind = 'inside' | 'harbor' | 'missing';
/** Green: came with the video (inside it, or a file already next to it). Gold: Harbor added it. */
export function chipKind(s: Pick<SubtitleRow, 'place' | 'origin'>): ChipKind {
	if (s.place === 'wish') return 'missing';
	return s.place === 'beside' && (s.origin === 'fetched' || s.origin === 'by_hand') ? 'harbor' : 'inside';
}
export function harborMade(s: Pick<SubtitleRow, 'place' | 'origin' | 'state'>): boolean {
	return chipKind(s) === 'harbor' && s.state === 'present';
}

/** "S1 E5", or "" for a movie. */
export function epCode(f: { season?: number; episode?: number }): string {
	if (f.season === undefined || f.season === null || f.episode === undefined || f.episode === null) return '';
	return `S${f.season} E${f.episode}`;
}

export function agoWords(iso: string | undefined, now = Date.now()): string {
	if (!iso) return '';
	const ms = now - Date.parse(iso);
	if (!Number.isFinite(ms)) return '';
	const m = Math.round(ms / 60000);
	if (m < 2) return 'just now';
	if (m < 60) return `${m} min ago`;
	const h = Math.round(m / 60);
	if (h < 48) return `${h} h ago`;
	return `${Math.round(h / 24)} days ago`;
}

/** The timing change a row's sync notes record, in plain words: "timing fixed by 1.2 s". */
export function syncWords(sync: Record<string, unknown> | undefined): string {
	const o = Number(sync?.offset_ms ?? 0);
	const fps = Number(sync?.from_fps ?? 0);
	if (!sync?.from_subtitle_id || (!o && !fps)) return '';
	const parts: string[] = [];
	if (o) parts.push(`timing fixed by ${(Math.abs(o) / 1000).toFixed(1)} s`);
	if (fps) parts.push('speed fixed');
	return parts.join(', ');
}

/** "Where they came from" for one episode. */
export function sourceWords(f: TabFile, now = Date.now()): string {
	const mine = f.subtitles.filter((s) => chipKind(s) === 'harbor');
	const parts: string[] = [];
	if (mine.length) {
		const s = mine[0];
		const sync = syncWords(s.sync);
		parts.push([s.site ? `From ${s.site}` : 'Added by Harbor', sync].filter(Boolean).join(', '));
	} else if (f.subtitles.some((s) => s.place === 'built_in')) parts.push('Inside the video');
	else if (f.subtitles.length) parts.push('Next to the video');
	if (f.missing.length) {
		const m = f.missing[0];
		const looked = m.tries ? agoWords((m as SubtitleRow & { last_tried_at?: string }).last_tried_at, now) : '';
		if (!f.subtitles.length) parts.push(m.tries ? `None found yet${looked ? `, looked ${looked}` : ''}` : 'Not looked for yet');
		else parts.push(`${m.forced ? 'forced one' : langWord(m.language)} not found yet`);
	}
	return parts.join(', ') || 'No subtitles wanted';
}

/** One episode's subtitles in words: "English and Spanish", "English (signs and songs)". */
export function hasWords(f: Pick<TabFile, 'subtitles'>): string {
	const xs = [...new Set(f.subtitles.map((s) => langWord(s.language) + (s.forced ? ' (signs and songs)' : s.hearing_impaired ? ' (hard of hearing)' : '')))];
	return xs.length > 1 ? `${xs.slice(0, -1).join(', ')} and ${xs[xs.length - 1]}` : (xs[0] ?? '');
}
/** What it still lacks: "No English yet", "No English signs and songs yet". */
export function lacksWords(f: Pick<TabFile, 'missing'>): string {
	const xs = [...new Set(f.missing.map((m) => langWord(m.language) + (m.forced ? ' signs and songs' : '')))];
	return xs.length ? `No ${xs.join(' or ')} yet` : '';
}

/** The Subtitles page's name says how things are: "120 videos need subtitles". */
export function subsTitle(s: Pick<Stats, 'missing' | 'reported'>): string {
	const n = s.missing + s.reported;
	return n ? `${n.toLocaleString('en-US')} ${n === 1 ? 'video needs' : 'videos need'} subtitles` : 'Everything has its subtitles';
}

/** How many have the first wanted language, for "33 of 35 with English". */
export function haveFirst(files: TabFile[]): { have: number; of: number; lang: string } {
	const lang = files.find((f) => f.wants.length)?.wants.find((w) => !w.forced)?.language ?? 'en';
	const have = files.filter((f) => f.subtitles.some((s) => !s.forced && s.language.split('-')[0] === lang.split('-')[0])).length;
	return { have, of: files.length, lang };
}

/** The sentence on top of the Subtitles tab. */
export function tabSentence(files: TabFile[], movie: boolean): string {
	if (!files.length) return movie ? 'The movie is not here yet, so there is nothing to add subtitles to.' : 'No episodes are here yet, so there is nothing to add subtitles to.';
	const { have, of, lang } = haveFirst(files);
	const word = langWord(lang);
	if (movie) {
		const f = files[0];
		if (!f.missing.length) return `The movie has every subtitle it wants.`;
		return `The movie is missing ${f.missing.map((m) => (m.forced ? `${langWord(m.language)} forced (signs and songs)` : langWord(m.language))).join(' and ')} subtitles.`;
	}
	const head = have === of ? (of === 1 ? `The one episode here has ${word} subtitles.` : `All ${of} episodes have ${word} subtitles.`) : `${have} of ${of} episodes have ${word} subtitles.`;
	const none = files.filter((f) => f.missing.some((m) => !m.forced) && !f.subtitles.some((s) => !s.forced)).map((f) => f.episode ?? 0);
	const forced = files.filter((f) => f.missing.some((m) => m.forced)).map((f) => f.episode ?? 0);
	const bits: string[] = [];
	if (none.length) bits.push(none.length === 1 ? `Episode ${none[0]} has none yet` : `${none.length} episodes have none yet`);
	if (forced.length) bits.push(forced.length === 1 ? `episode ${forced[0]} is missing its forced (signs and songs) subtitles` : `${forced.length} episodes are missing their forced (signs and songs) subtitles`);
	if (!bits.length) return head;
	const tail = bits.join(', and ');
	return `${head} ${tail.charAt(0).toUpperCase()}${tail.slice(1)}.`;
}

/** Groups episodes by season, in order. A movie is one group with season null. */
export function bySeason(files: TabFile[]): { season: number | null; files: TabFile[] }[] {
	const out: { season: number | null; files: TabFile[] }[] = [];
	for (const f of files) {
		const s = f.season ?? null;
		let g = out.find((x) => x.season === s);
		if (!g) out.push((g = { season: s, files: [] }));
		g.files.push(f);
	}
	return out;
}

/** The plain facts under an option: "Hard of hearing · 3,100 downloads". */
export function optionFacts(o: Option): string[] {
	const out: string[] = [];
	if (o.score.parts.some((p) => p.name === 'sync' && p.matched)) out.push('Synced');
	out.push(o.hearing_impaired ? 'Hard of hearing' : 'Not for hard of hearing');
	if (o.forced) out.push('Forced (signs and songs)');
	if (o.downloads) out.push(`${o.downloads.toLocaleString('en-US')} downloads`);
	if (o.trusted) out.push('Trusted uploader');
	if (o.machine_made) out.push(o.machine_made === 'transcribed' ? 'Written by a machine' : 'Machine translated');
	return out;
}

/** The colour of an option's score: good at the pass mark, close within 20, else poor. */
export function scoreTone(o: Pick<Option, 'score' | 'passes'>, pass: number): 'good' | 'ok' | 'bad' {
	if (o.score.refused) return 'bad';
	if (o.passes) return 'good';
	return o.score.total >= pass - 20 ? 'ok' : 'bad';
}

/** Filters Choose subtitles applies. */
export function filterOptions(opts: Option[], f: { forcedOnly: boolean; hideHI: boolean }): Option[] {
	return opts.filter((o) => (!f.forcedOnly || o.forced) && (!f.hideHI || !o.hearing_impaired));
}

/** 00:01:12 for a line's time. */
export function clockAt(ms: number): string {
	const s = Math.max(0, Math.floor(ms / 1000));
	const p = (n: number) => String(n).padStart(2, '0');
	return `${p(Math.floor(s / 3600))}:${p(Math.floor((s % 3600) / 60))}:${p(s % 60)}`;
}

/** "-1.8 s" or "+0.4 s" for a timing change. */
export function offsetLabel(ms: number): string {
	if (!ms) return '0.0 s';
	return `${ms > 0 ? '+' : '-'}${(Math.abs(ms) / 1000).toFixed(1)} s`;
}

/** What a timing change does, for the line under the match: "Every line moved 1.8 s earlier." */
export function movedLine(ms: number): string {
	if (!ms) return 'The lines stay where they are.';
	return `Every line moved ${(Math.abs(ms) / 1000).toFixed(1)} s ${ms > 0 ? 'later' : 'earlier'}.`;
}

/** Slides the line bars of the timing view by a change in ms (each bar is 200 ms). */
export function shiftBars(bars: number[], ms: number): number[] {
	const k = Math.round(ms / 200);
	return bars.map((_, i) => bars[i - k] ?? 0);
}

/** The percent on the "Have English" tile. */
export function percent(n: number, of: number): string {
	if (!of) return '–';
	const p = (n / of) * 100;
	return `${p >= 99.5 && n < of ? 99 : Math.round(p)}%`;
}

/** The subtitle lines for Home's Needs you card: today's arrivals without subtitles, and Glowfin reports. */
export function subtitleNeeds(s: Stats | null): { key: string; title: string; text: string }[] {
	if (!s) return [];
	const out: { key: string; title: string; text: string }[] = [];
	if (s.arrived_today > 0)
		out.push({
			key: 'subs-today',
			title: s.arrived_today === 1 ? 'Something that came in today has no subtitles yet' : `${s.arrived_today} things that came in today have no subtitles yet`,
			text: s.watch_only ? 'Harbor is only watching for now; Bazarr is still getting them' : `Harbor keeps looking every ${s.look_hours} hours, or pick some yourself`
		});
	if (s.reported > 0)
		out.push({
			key: 'subs-reported',
			title: s.reported === 1 ? 'Someone said subtitles are wrong in Glowfin' : `${s.reported} subtitle problems were reported in Glowfin`,
			text: 'Out of step or wrong words; see what Harbor did about it'
		});
	return out;
}
