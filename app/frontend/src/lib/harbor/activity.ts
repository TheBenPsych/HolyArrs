// Harbor's Activity pages (redesign 3, part 4; Ben approved batch 5 on
// 2026-11-30): Downloads, History and Calendar. These are the pure helpers
// the three pages share, so they are testable without a browser.
//
// Downloads: four facts on top, problems first (one fix button each), then
// Coming in, then Next up. A problem opens a drawer that tells the story of
// what Harbor tried, with three choices: Wait, Choose a copy, Stop looking.
// History: plain sentences grouped by day, with Put it back for anything in
// the recycle bin. Calendar: each card says if it is here, or when Harbor
// usually gets it.

import { downloadProblem as dlProblem, stageOf } from '#lib/downloads/index.ts';
import { itemDot, ymd } from '#lib/discover/index.ts';
import { readTags } from '#lib/mediafiles/index.ts';
import { bytes } from '#lib/core/format.ts';
import { plainReason } from '#lib/core/plain.ts';
import type { CalendarEntry, Decision, DownloadRow, EventRecord, ReleaseView, TitleView } from '#lib/core/types.ts';
import { rowWhat } from './board.ts';
import { shelfOf, type ShelfId } from './shelves.ts';

// ---------- Small words ----------

export const KIND_ONE: Record<ShelfId, string> = { movie: 'Movie', show: 'Show', anime: 'Anime', artist: 'Music', manga: 'Manga' };
export const SHELF_PLACE: Record<ShelfId, string> = { movie: 'Movies', show: 'Shows', anime: 'Anime', artist: 'Music', manga: 'Manga' };

/** A row's kind, read from its Library title (anime is a show with the anime look). */
export function kindFor(titleId: number | null | undefined, rowKind: string | undefined, titles: Map<number, TitleView>): ShelfId {
	const t = titleId ? titles.get(titleId) : undefined;
	if (t) return shelfOf(t) ?? 'movie';
	return rowKind === 'show' ? 'show' : rowKind === 'artist' ? 'artist' : 'movie';
}

/** "4 min left", "1 h 10 min left". */
export function leftWords(sec: number | undefined): string {
	if (!sec || sec <= 0 || !Number.isFinite(sec)) return '';
	if (sec < 60) return 'under a minute left';
	const m = Math.round(sec / 60);
	if (m < 60) return `${m} min left`;
	const h = Math.floor(m / 60);
	const r = m % 60;
	if (h >= 48) return `${Math.round(h / 24)} days left`;
	return r ? `${h} h ${r} min left` : `${h} h left`;
}

/** "45.9 MB/s". */
export function rate(bps: number | undefined): string {
	if (!bps || bps <= 0) return '';
	if (bps >= 1024 ** 2) {
		const mb = bps / 1024 ** 2;
		return `${mb >= 100 ? Math.round(mb) : mb.toFixed(1)} MB/s`;
	}
	return `${Math.max(1, Math.round(bps / 1024))} KB/s`;
}

/** A clock time in plain words: "9 PM", "9:30 PM". */
export function clockWords(d: Date): string {
	const h = d.getHours();
	const m = d.getMinutes();
	const h12 = h % 12 || 12;
	const ampm = h < 12 ? 'AM' : 'PM';
	return m ? `${h12}:${String(m).padStart(2, '0')} ${ampm}` : `${h12} ${ampm}`;
}

/** Rounds to the nearest half hour, so a usual time reads "9 PM", not "9:07 PM". */
export function roundHalfHour(d: Date): Date {
	const step = 30 * 60_000;
	return new Date(Math.round(d.getTime() / step) * step);
}

/** "S2 E7", "S2 E7, E8", "Season 3". */
export function episodeWords(r: Pick<DownloadRow, 'episodes' | 'pack'>): string {
	return rowWhat({ episodes: r.episodes });
}

/** Which app started a download: Harbor itself, or another one, read from the label that app puts on it. */
export function startedBy(r: Pick<DownloadRow, 'outside' | 'category' | 'tags'>): string {
	if (!r.outside) return 'Harbor';
	const mark = [r.category ?? '', ...(r.tags ?? [])].join(' ').toLowerCase();
	for (const app of ['Sonarr', 'Radarr', 'Lidarr', 'Readarr', 'Chaptarr', 'Glowfin']) if (mark.includes(app.toLowerCase())) return app;
	// The names those apps use when nobody changed them.
	if (/\btv\b/.test(mark)) return 'Sonarr';
	return 'another app';
}

/** Why a download is happening: who asked, or that it came by itself. */
export function whyWords(r: Pick<DownloadRow, 'requested_by' | 'kind' | 'episodes'>, hasCopy = false): string {
	const who = (r.requested_by ?? '').trim();
	if (who) return `${who.split(/[,;]/)[0].trim()} asked`;
	if (hasCopy) return 'Better copy';
	if (r.kind === 'show' && r.episodes?.length) return 'New episode';
	if (r.kind === 'artist') return 'New album';
	return 'You follow it';
}

// ---------- Downloads ----------

export type FixAction = 'another' | 'choose' | 'look' | 'import' | 'tower' | 'resume';

export interface ProblemItem {
	key: string;
	kind: ShelfId;
	titleId: number;
	name: string;
	/** The episode or album, if any. */
	what: string;
	/** The red line, in plain words. */
	reason: string;
	/** The one fix button. */
	fix: { label: string; action: FixAction };
	downloadId?: number;
	slotId?: number;
	art?: string;
	/** When Harbor tries again by itself, when known. */
	retryAt?: string;
	since?: string;
	who?: string;
	/** A needs-a-decision card (no download, or the download's import is stuck). */
	decision?: Decision;
	row?: DownloadRow;
}

const DECISION_WHY: Record<Decision['why'], string> = {
	ran_out: 'no copy passed the checks',
	conflict: 'the files do not match what was asked for',
	not_replaced: 'the new copy is not better than the one here',
	not_sent: 'the download app did not take it',
	link_refused: 'the file could not be put in its folder',
	taken: 'another file is already in its place'
};

/** A decision's red line in plain words ("Episode 1155 · no copy passed the checks"). */
export function decisionReason(d: Pick<Decision, 'why' | 'reason'>): string {
	const base = DECISION_WHY[d.why] ?? 'it needs a look';
	const extra = (d.reason ?? '').trim();
	if (!extra) return base;
	// HolyArrs's own reason is often more exact (password-locked files and so on).
	return /password|fake|sample|virus|exe\b|wrong size/i.test(extra) ? `only fake copies found (${extra.replace(/\.$/, '').toLowerCase()})` : base;
}

/** A download's red line in plain words, or null when it is fine. */
export function rowReason(r: DownloadRow, now = Date.now()): string | null {
	const stage = stageOf(r);
	const p = dlProblem(r);
	const stuckFor = (() => {
		const since = Date.parse(r.updated_at || r.started_at || '');
		if (!Number.isFinite(since)) return '';
		const h = Math.floor((now - since) / 3_600_000);
		return h >= 2 ? ` for ${h} hours` : '';
	})();
	if (stage === 'failed') {
		if (r.phase === 'import_refused') return r.refused_why ? `The file was turned away: ${r.refused_why}` : 'The file was turned away when Harbor checked it';
		return r.text ? `The download failed: ${r.text.replace(/\.$/, '')}` : 'The download failed';
	}
	if (stage === 'decide') return 'It needs a decision before it can come in';
	if (!p || p.tone !== 'fail') {
		if (stage === 'stalled' && p?.text === 'no peers') return `Stuck at ${Math.floor((r.progress ?? 0) * 100)}%${stuckFor}, nobody is sharing it`;
		return null;
	}
	switch (p.text) {
		case 'no full copy':
			return `Stuck at ${Math.floor((r.progress ?? 0) * 100)}%${stuckFor}, nobody is sharing the last piece`;
		case 'tracker error':
			return 'The site it came from stopped answering for it';
		case 'import blocked':
			return 'It finished but could not be put in its folder';
		case 'missing articles':
			return 'Parts of the file are missing on the server';
		case 'repair needed':
			return 'The file came in broken and could not be fixed';
	}
	return r.text || 'It stopped';
}

/** The one fix button for a stuck download. */
export function rowFix(r: DownloadRow): ProblemItem['fix'] {
	if (r.phase === 'import_refused' && r.can_import) return { label: 'Try again', action: 'import' };
	if (r.phase === 'import_refused' || stageOf(r) === 'decide') return { label: 'Choose a copy', action: 'choose' };
	if (/every download on this downloader stopped/i.test(r.text ?? '')) return { label: 'Open Tower', action: 'tower' };
	return { label: 'Get another copy', action: 'another' };
}

/** Problems: decisions and stuck downloads, one row per thing, worst first. */
export function problemItems(rows: DownloadRow[], decisions: Decision[], titles: Map<number, TitleView>, now = Date.now()): ProblemItem[] {
	const out: ProblemItem[] = [];
	const decided = new Set<number>();
	for (const d of decisions) {
		if (d.download_id) decided.add(d.download_id);
		const what = d.episode ? rowWhat({ episodes: [d.episode] }) : (d.album ?? '');
		out.push({
			key: `d${d.slot_id}`,
			kind: kindFor(d.title_id, d.kind, titles),
			titleId: d.title_id,
			name: d.title,
			what,
			reason: decisionReason(d),
			fix: d.why === 'ran_out' ? { label: 'Choose a copy', action: 'choose' } : d.import_file || d.why === 'taken' ? { label: 'Choose a copy', action: 'choose' } : { label: 'Look again', action: 'look' },
			slotId: d.slot_id,
			downloadId: d.download_id,
			art: d.artwork ?? titles.get(d.title_id)?.artwork?.[0],
			retryAt: d.retry_at,
			since: d.since,
			decision: d
		});
	}
	for (const r of rows) {
		if (r.outside || decided.has(r.id)) continue;
		const reason = rowReason(r, now);
		if (!reason) continue;
		out.push({
			key: `r${r.id}`,
			kind: kindFor(r.title_id, r.kind, titles),
			titleId: r.title_id ?? 0,
			name: r.title || r.name,
			what: episodeWords(r) || r.album || '',
			reason,
			fix: rowFix(r),
			downloadId: r.id,
			slotId: r.episodes?.length === 1 ? r.episodes[0].slot_id : undefined,
			art: (r.title_id ? titles.get(r.title_id)?.artwork?.[0] : undefined) ?? r.artwork,
			since: r.updated_at,
			who: r.requested_by,
			row: r
		});
	}
	return out;
}

export interface FlowItem {
	key: string;
	id: number;
	kind: ShelfId;
	titleId: number;
	name: string;
	/** "S2 E4", or the album. */
	what: string;
	/** The copy: "1080p web". */
	line: string;
	progress: number;
	done: string;
	speed: string;
	left: string;
	why: string;
	art?: string;
	paused: boolean;
	canAct: boolean;
	/** Next up only: what Harbor is doing ("Filing", "Waiting its turn"). */
	step?: string;
	stepLine?: string;
	/** Who started it: "Harbor", "Sonarr", "another app". */
	by: string;
	/** The numbers behind done, speed and left, for the finish time. */
	size?: number;
	bps?: number;
	eta?: number;
	/** The Downloader and hash of a download another app started; its buttons go through the Downloader itself. */
	outside?: { downloader: number; hash: string };
}

/** One key per download; the rows of another app have no number of their own. */
const rowKey = (r: Pick<DownloadRow, 'id' | 'client_item' | 'downloader_id' | 'hash'>) => (r.client_item && r.hash ? `c${r.downloader_id}-${r.hash}` : `r${r.id}`);

/** Splits the rest of the list into Coming in (downloading) and Next up (queued, checking, filing). */
export function flowItems(rows: DownloadRow[], problemKeys: Set<string>, titles: Map<number, TitleView>): { coming: FlowItem[]; next: FlowItem[] } {
	const coming: FlowItem[] = [];
	const next: FlowItem[] = [];
	for (const r of rows) {
		// Another app's downloads count in the speed, so they show too; ones that already finished do not.
		if (problemKeys.has(rowKey(r)) || (r.outside && (r.progress ?? 0) >= 1)) continue;
		const stage = stageOf(r);
		if (stage === 'done' || stage === 'seeding' || stage === 'failed') continue;
		const t = r.title_id ? titles.get(r.title_id) : undefined;
		const kind = kindFor(r.title_id, r.kind, titles);
		const what = episodeWords(r) || (r.kind === 'artist' ? r.album || '' : '');
		const line = [r.version, r.kind === 'artist' ? r.source_name : ''].filter(Boolean).join(', ');
		const base: FlowItem = {
			key: rowKey(r),
			id: r.id,
			by: startedBy(r),
			size: r.size || undefined,
			bps: r.speed || undefined,
			eta: r.eta,
			outside: r.client_item && r.downloader_id && r.hash ? { downloader: r.downloader_id, hash: r.hash } : undefined,
			kind,
			titleId: r.title_id ?? 0,
			name: r.title || r.name,
			what,
			line,
			progress: Math.max(0, Math.min(1, r.progress ?? 0)),
			done: r.size ? `${bytes((r.progress ?? 0) * r.size)} of ${bytes(r.size)}` : '',
			speed: rate(r.speed),
			left: leftWords(r.eta),
			why: r.outside ? '' : whyWords(r),
			art: t?.artwork?.[0] ?? r.artwork,
			paused: stage === 'paused',
			canAct: r.can_act
		};
		if (stage === 'downloading' || stage === 'stalled' || stage === 'paused') coming.push(base);
		else if (stage === 'importing' || stage === 'checking') next.push({ ...base, step: 'Filing', stepLine: `Checking the file and putting it in ${SHELF_PLACE[kind]}` });
		else next.push({ ...base, step: 'Waiting its turn', stepLine: r.queue_pos ? `Number ${r.queue_pos} in line` : 'Starts when a spot frees up' });
	}
	return { coming, next };
}

/** What a found copy is, in a few words: "1080p web, HDR", "FLAC 24-bit". */
export function copyWords(r: Pick<ReleaseView, 'read' | 'name'>): string {
	return readTags(r).slice(0, 3).join(', ') || 'A copy';
}

/** Why a found copy did not pass, or '' when it did. */
export function whyNot(r: Pick<ReleaseView, 'state' | 'needs_force' | 'reasons' | 'turned_down_for'>): string {
	if (r.state === 'turned_down') return r.turned_down_for ? `You blocked it: ${r.turned_down_for}` : 'It is on the skipped list';
	const fails = (r.reasons ?? []).filter((x) => x.effect === 'fail').map((x) => plainReason(x.text).text);
	if (r.needs_force) return fails[0] ? fails[0].charAt(0).toUpperCase() + fails[0].slice(1) : 'It did not pass the checks';
	return r.state === 'chosen' ? 'Already tried' : '';
}

// ---------- The problem drawer's story ----------

export interface StoryLine {
	text: string;
	at?: string;
	tone: 'info' | 'fail' | 'ok' | 'next';
}

const STORY_KINDS = new Set([
	'search_done', 'search_failed', 'release_chosen', 'release_chosen_by_hand', 'release_turned_down', 'release_held', 'download_sent',
	'download_failed', 'download_vanished', 'download_stalled', 'import_failed', 'import_rejected', 'needs_decision', 'download_removed'
]);

/** Event kinds the drawer asks History for. */
export const STORY_QUERY = [...STORY_KINDS].join(',');

const str = (v: unknown) => (typeof v === 'string' ? v.trim() : '');

/** A turned-down copy's name and reason, from the event's words ("Turned down <copy>: <why>"). */
export function turnedDown(e: Pick<EventRecord, 'Summary' | 'Data'>): { release: string; why: string } {
	const m = /^Turned down (.+?): (.+)$/.exec(e.Summary ?? '');
	const d = e.Data ?? {};
	return { release: str(d.release) || (m?.[1] ?? ''), why: (str(d.reason) || (m?.[2] ?? '')).replace(/\.$/, '') };
}

/** One event as a line of the story. */
export function storyLine(e: EventRecord): StoryLine | null {
	if (!STORY_KINDS.has(e.Kind)) return null;
	const d = e.Data ?? {};
	const release = str(d.release) || str(d.release_name);
	const site = str(d.source) || str(d.source_name);
	const why = str(d.reason) || str(d.why);
	const m = /\((\d+) found, (\d+) refused\)/.exec(e.Summary);
	switch (e.Kind) {
		case 'search_done':
			if (m) return { text: Number(m[1]) ? `Found ${m[1]} ${Number(m[1]) === 1 ? 'copy' : 'copies'}${Number(m[2]) ? `, ${m[2]} turned away by the checks` : ''}` : 'Looked, found nothing yet', at: e.At, tone: 'info' };
			return { text: /no Release passed/i.test(e.Summary) ? 'Looked, but no copy passed the checks' : 'Looked for a copy', at: e.At, tone: 'info' };
		case 'search_failed':
			return { text: 'Looked, but the search sites did not answer', at: e.At, tone: 'fail' };
		case 'release_chosen':
		case 'release_chosen_by_hand':
			return { text: `Picked ${release || 'a copy'}${site ? ` from ${site}` : ''}${e.Kind === 'release_chosen_by_hand' ? ' (picked by hand)' : ''}`, at: e.At, tone: 'info' };
		case 'release_turned_down': {
			const td = turnedDown(e);
			return { text: `Skipped ${td.release || 'a copy'}${td.why ? `: ${td.why}` : ''}. Blocked it so it won't be picked again.`, at: e.At, tone: 'fail' };
		}
		case 'release_held':
			return { text: `Held a copy back${why ? `: ${why.replace(/\.$/, '')}` : ''}`, at: e.At, tone: 'info' };
		case 'download_sent':
			return { text: `Sent ${release || 'it'} to the download app`, at: e.At, tone: 'info' };
		case 'download_stalled':
			return { text: 'The download stopped moving', at: e.At, tone: 'fail' };
		case 'download_failed':
		case 'download_vanished':
			return { text: `The download failed${why ? `: ${why.replace(/\.$/, '')}` : ''}`, at: e.At, tone: 'fail' };
		case 'import_failed':
		case 'import_rejected':
			return { text: `The file was turned away${why ? `: ${why.replace(/\.$/, '')}` : ''}`, at: e.At, tone: 'fail' };
		case 'needs_decision':
			return { text: 'Stopped and waited for you', at: e.At, tone: 'fail' };
		case 'download_removed':
			return { text: 'The download was removed', at: e.At, tone: 'info' };
	}
	return null;
}

/** The story: oldest first, then what happens next. */
export function storyOf(events: EventRecord[], p: Pick<ProblemItem, 'retryAt' | 'reason'>, now = new Date()): StoryLine[] {
	const lines = [...events]
		.sort((a, b) => Date.parse(a.At) - Date.parse(b.At))
		.map(storyLine)
		.filter((l): l is StoryLine => !!l);
	// Same words in a row (several copies skipped) fold into one.
	const folded: StoryLine[] = [];
	for (const l of lines) {
		const last = folded.at(-1);
		if (last && last.text === l.text) continue;
		folded.push(l);
	}
	const tail = folded.slice(-6);
	tail.push({ text: nextWords(p.retryAt, now), tone: 'next' });
	return tail;
}

/** "Tries again by itself at 9 PM." */
export function nextWords(retryAt: string | undefined, now = new Date()): string {
	const at = retryAt ? Date.parse(retryAt) : NaN;
	if (Number.isFinite(at) && at > now.getTime()) {
		const d = new Date(at);
		const when = ymd(d) === ymd(now) ? `at ${clockWords(d)}` : `${d.toLocaleDateString('en-US', { weekday: 'long' })} at ${clockWords(d)}`;
		return `Tries again by itself ${when}.`;
	}
	return 'Keeps looking by itself every few hours.';
}

/** The Wait choice's line. */
export function waitWords(retryAt: string | undefined, now = new Date()): string {
	const at = retryAt ? Date.parse(retryAt) : NaN;
	if (Number.isFinite(at) && at > now.getTime()) return `Harbor tries again at ${clockWords(new Date(at))} by itself. Usually fixes itself.`;
	return 'Harbor keeps trying by itself. Usually fixes itself.';
}

// ---------- History ----------

export type HistoryChip = 'all' | 'arrived' | 'better' | 'skipped' | 'asked' | 'subtitles' | 'removed';

export const HISTORY_CHIPS: { id: HistoryChip; label: string; kinds: string[] }[] = [
	{ id: 'all', label: 'Everything', kinds: [] },
	{ id: 'arrived', label: 'Arrived', kinds: ['import_done', 'import_partly_done'] },
	{ id: 'better', label: 'Better copies', kinds: ['file_replaced'] },
	{ id: 'skipped', label: 'Skipped', kinds: ['release_turned_down', 'download_failed', 'download_vanished', 'import_failed', 'import_rejected', 'stopped_looking'] },
	{ id: 'asked', label: 'Asked', kinds: ['ask_made', 'ask_approved', 'ask_turned_down', 'ask_not_added'] },
	{ id: 'subtitles', label: 'Subtitles', kinds: ['subtitle_saved', 'subtitle_upgraded', 'subtitle_synced'] },
	{ id: 'removed', label: 'Removed', kinds: ['title_removed', 'episodes_removed', 'movie_file_removed', 'file_held', 'download_removed'] }
];

/** Everything: the kinds that tell the story of the Library, not routine checks. */
export const HISTORY_ALL = [...new Set(HISTORY_CHIPS.flatMap((c) => c.kinds).concat(['title_added', 'needs_decision', 'free_space_low']))];

export function readChip(v: string | null): HistoryChip {
	return HISTORY_CHIPS.some((c) => c.id === v) ? (v as HistoryChip) : 'all';
}

export interface HistoryLine {
	key: string;
	id: number;
	head: string;
	sub: string;
	icon: 'check' | 'x' | 'arrow' | 'requests' | 'subtitle' | 'folder' | 'plus' | 'alert' | 'clock';
	tone: 'ok' | 'fail' | 'info' | 'ask' | 'idle';
	kind: ShelfId | null;
	at: string;
	titleId: number | null;
	/** Put it back is offered (the files sit in the recycle bin). */
	undo: boolean;
}

/** "S4 E2" from "S04E02" or "S4E2"; anything else as it is. */
export function epShort(ep: string | undefined): string {
	if (!ep) return '';
	return ep.replace(/S0*(\d+)\s*E0*(\d+)/gi, 'S$1 E$2').replace(/\s*[-–]\s*E0*(\d+)/g, '-E$1');
}

const UNDO_KINDS = new Set(['file_replaced', 'movie_file_removed', 'episodes_removed', 'title_removed', 'file_held']);
/** How long the recycle bin keeps files. */
export const BIN_DAYS = 7;

/** One event as a plain sentence ("Sinners arrived in Movies"). */
export function historyLine(e: EventRecord, titles: Map<number, TitleView>, now = new Date()): HistoryLine {
	const d = e.Data ?? {};
	const t = e.TitleID ? titles.get(e.TitleID) : undefined;
	const kind = t ? shelfOf(t) : null;
	const name = e.title_name || t?.name || str(d.name) || str(d.title) || 'Something';
	const ep = epShort(e.episode);
	const full = ep ? `${name} ${ep}` : name;
	const who = e.actor_name && e.Actor?.kind === 'user' ? e.actor_name : '';
	const asked = (e.asked_names ?? []).filter(Boolean)[0];
	const release = str(d.release) || str(d.release_name);
	const sizeN = typeof d.size === 'number' ? d.size : typeof d.new_size === 'number' ? d.new_size : 0;
	const size = sizeN > 0 ? bytes(sizeN as number) : '';
	const site = str(d.source) || str(d.source_name);
	const why = str(d.reason) || str(d.why);
	const base = { key: `e${e.ID}`, id: e.ID, kind, at: e.At, titleId: e.TitleID };
	const recent = now.getTime() - Date.parse(e.At) < BIN_DAYS * 86_400_000;
	const undo = recent && UNDO_KINDS.has(e.Kind) && !(e.Kind === 'title_removed' && d.delete_files !== true);
	const join = (...p: (string | false | undefined)[]) => p.filter(Boolean).join(' · ');
	switch (e.Kind) {
		case 'import_done':
		case 'import_partly_done':
			return { ...base, head: `${full} ${e.Kind === 'import_partly_done' ? 'partly arrived' : 'arrived'} in ${kind ? SHELF_PLACE[kind] : 'the Library'}`, sub: join(e.version, size, site && `from ${site}`, asked && `${asked} asked`), icon: 'check', tone: 'ok', undo: false };
		case 'file_replaced': {
			const from = str(d.old_quality);
			const to = str(d.new_quality) || e.version;
			return { ...base, head: `${full} got a better copy`, sub: join(from && to ? `${from} to ${to}` : to, 'old copy moved to the recycle bin'), icon: 'arrow', tone: 'info', undo };
		}
		case 'release_turned_down': {
			const td = turnedDown(e);
			return { ...base, head: `Skipped a ${/fake|password|exe|virus/i.test(td.why) ? 'fake ' : ''}copy of ${full}`, sub: join(td.why, "blocked so it won't be picked again"), icon: 'x', tone: 'fail', undo: false };
		}
		case 'download_failed':
		case 'download_vanished':
			return { ...base, head: `The download of ${full} failed`, sub: join(why.replace(/\.$/, ''), 'Harbor looks for another copy'), icon: 'x', tone: 'fail', undo: false };
		case 'import_failed':
		case 'import_rejected':
			return { ...base, head: `A copy of ${full} was turned away`, sub: join(why.replace(/\.$/, ''), release), icon: 'x', tone: 'fail', undo: false };
		case 'stopped_looking':
			return { ...base, head: `Stopped looking for ${full}`, sub: who ? `${who} did this` : '', icon: 'x', tone: 'idle', undo: false };
		case 'needs_decision':
			return { ...base, head: `${full} needs a look`, sub: 'Open Downloads to choose what to do', icon: 'alert', tone: 'fail', undo: false };
		case 'ask_made':
			return { ...base, head: `${who || asked || 'Someone'} asked for ${name}`, sub: str(d.state) === 'approved' ? 'Approved by itself' : 'Waiting for you', icon: 'requests', tone: 'ask', undo: false };
		case 'ask_approved':
			return { ...base, head: `${name} was approved`, sub: join(who && `${who} approved it`, asked && `${asked} asked`), icon: 'check', tone: 'ask', undo: false };
		case 'ask_turned_down':
			return { ...base, head: `${name} was turned down`, sub: join(str(d.note) || str(d.reason), asked && `${asked} asked`), icon: 'x', tone: 'idle', undo: false };
		case 'ask_not_added':
			return { ...base, head: `${name} could not be added`, sub: why, icon: 'x', tone: 'fail', undo: false };
		case 'subtitle_saved':
		case 'subtitle_upgraded':
		case 'subtitle_synced': {
			const lang = str(d.language_name) || str(d.language) || '';
			const verb = e.Kind === 'subtitle_synced' ? 'Fixed the subtitle timing' : `Found ${lang ? `${lang} ` : ''}subtitles`;
			return { ...base, head: `${verb} for ${full}`, sub: site ? `From ${site}` : '', icon: 'subtitle', tone: 'idle', undo: false };
		}
		case 'title_removed':
			return { ...base, head: `Removed ${name}${d.delete_files === true ? ' from the disk' : ' from Harbor'}`, sub: join(who ? (who === 'you' ? 'You did this' : `${who} did this`) : '', size && `${size} freed`, undo && `in the recycle bin for ${BIN_DAYS} days`, d.delete_files !== true && 'the files stay'), icon: 'folder', tone: 'idle', undo };
		case 'episodes_removed':
		case 'movie_file_removed':
		case 'file_held':
			return { ...base, head: `Removed ${full} from the disk`, sub: join(who && `${who} did this`, size && `${size} freed`, undo && `in the recycle bin for ${BIN_DAYS} days`), icon: 'folder', tone: 'idle', undo };
		case 'download_removed':
			return { ...base, head: `Removed the download of ${full}`, sub: who ? `${who} did this` : '', icon: 'folder', tone: 'idle', undo: false };
		case 'title_added':
			return { ...base, head: `${name} was added`, sub: join(asked && `${asked} asked`, who && !asked && `${who} added it`), icon: 'plus', tone: 'info', undo: false };
		case 'free_space_low':
			return { ...base, head: 'Space is running low', sub: e.Summary, icon: 'alert', tone: 'fail', undo: false };
	}
	return { ...base, head: e.Summary || full, sub: '', icon: 'clock', tone: 'idle', undo: false };
}

/** "Today", "Yesterday", "Monday 24 November". */
export function dayHeading(at: string, now = new Date()): string {
	const d = new Date(at);
	const today = ymd(now);
	const k = ymd(d);
	if (k === today) return 'Today';
	const y = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
	if (k === ymd(y)) return 'Yesterday';
	return d.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric', ...(d.getFullYear() !== now.getFullYear() ? { year: 'numeric' } : {}) });
}

/** Groups lines by their local day, newest first. */
export function byDayGroups<T extends { at: string }>(lines: T[], now = new Date()): { day: string; label: string; items: T[] }[] {
	const out: { day: string; label: string; items: T[] }[] = [];
	for (const l of lines) {
		const k = ymd(new Date(l.at));
		const g = out.at(-1);
		if (g && g.day === k) g.items.push(l);
		else out.push({ day: k, label: dayHeading(l.at, now), items: [l] });
	}
	return out;
}

/** Held files that belong to an event: same title, put in the bin within two minutes of it. */
export function heldForEvent<T extends { id: number; title_id: number; deleted_at: string }>(files: T[], e: Pick<EventRecord, 'TitleID' | 'At'>): T[] {
	const at = Date.parse(e.At);
	return files.filter((f) => f.title_id === e.TitleID && Math.abs(Date.parse(f.deleted_at) - at) <= 120_000);
}

/** Finished keeps 30 days. */
export const FINISHED_DAYS = 30;

// ---------- Calendar ----------

export type CalView = 'week' | 'month' | 'list';
export type CalChip = 'all' | 'movies' | 'shows' | 'anime' | 'music' | 'books' | 'manga';

export function readCalView(v: string | null, phone: boolean): CalView {
	if (v === 'week' || v === 'month' || v === 'list') return phone ? 'list' : v;
	return phone ? 'list' : 'week';
}

export interface Usual {
	title_id: number;
	delay_min: number;
	samples: number;
}

export interface CardStatus {
	/** Under the name: "S4 E2", "In cinemas", "Out on disc". */
	what: string;
	/** The dot line: "Here", "Gets it at 9 PM", "Just so you know". */
	when: string;
	tone: 'here' | 'getting' | 'soon' | 'info' | 'late';
}

/** What a calendar card says: here already, or when Harbor usually gets it. */
export function cardStatus(e: CalendarEntry, usual: Usual | undefined, now = new Date()): CardStatus {
	const dot = itemDot(e, ymd(now));
	const ep = e.kind === 'episode' ? (e.season != null && e.episode != null ? (e.season === 0 ? `Special ${e.episode}` : `S${e.season} E${e.episode}`) : e.episode_name ?? '') : '';
	const what = e.kind === 'episode' ? ep : e.kind === 'album' ? (e.album ?? 'New album') : e.kind === 'cinema' ? 'In cinemas' : e.kind === 'physical' ? 'Out on disc' : 'Out to stream';
	if (dot === 'have') return { what, when: 'Here', tone: 'here' };
	if (dot === 'getting') return { what, when: 'Coming in now', tone: 'getting' };
	if (e.kind === 'cinema' || e.kind === 'physical') return { what, when: 'Just so you know', tone: 'info' };
	if (dot === 'problem' || (dot === 'missing' && Date.parse(e.date) < now.getTime() - 86_400_000)) return { what, when: 'Not here yet, still looking', tone: 'late' };
	if (e.kind === 'episode' && usual && usual.samples >= 2) {
		const at = roundHalfHour(new Date(Date.parse(e.date) + usual.delay_min * 60_000));
		const airDay = e.timed ? ymd(new Date(e.date)) : (e.air_day ?? ymd(new Date(e.date)));
		const days = Math.round((Date.parse(ymd(at)) - Date.parse(airDay)) / 86_400_000);
		if (days <= 0) return { what, when: `Gets it at ${clockWords(at)}`, tone: 'soon' };
		if (days === 1) return { what, when: `Gets it the next day, ${clockWords(at)}`, tone: 'soon' };
		return { what, when: `Usually ${days} days after it airs`, tone: 'soon' };
	}
	return { what, when: 'Gets it that day', tone: 'soon' };
}

/** Which calendar chip an entry belongs to. */
export function calChipOf(e: CalendarEntry, titles: Map<number, TitleView>): CalChip {
	if (e.kind === 'album') return 'music';
	if (e.kind === 'episode') {
		const t = titles.get(e.title_id);
		return t && shelfOf(t) === 'anime' ? 'anime' : 'shows';
	}
	return 'movies';
}

/** Seven days from a Monday. */
export function weekDays(monday: Date): Date[] {
	return Array.from({ length: 7 }, (_, i) => new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i));
}

/** The six weeks a month view shows (Monday first). */
export function monthGrid(month: Date): Date[] {
	const first = new Date(month.getFullYear(), month.getMonth(), 1);
	const start = new Date(first.getFullYear(), first.getMonth(), first.getDate() - ((first.getDay() + 6) % 7));
	return Array.from({ length: 42 }, (_, i) => new Date(start.getFullYear(), start.getMonth(), start.getDate() + i));
}
