// Harbor's Ask bar: the one search box also takes plain commands and
// questions. ask() reads what was typed and says what Harbor can do with it;
// plain titles fall through to HolyArrs's own search, unchanged.
// Design: harbor-5-from-scratch, screen 5.

import type { Ask } from '#lib/core/types.ts';
import { askLane } from './board.ts';
import { ago, clock } from './today.ts';

export type AskCommand =
	| { kind: 'get'; q: string }
	| { kind: 'why'; q: string }
	| { kind: 'pause' }
	| { kind: 'resume' }
	| { kind: 'approveAll' }
	| { kind: 'restart'; q: string }
	| { kind: 'missing'; q: string }
	| { kind: 'go'; href: string; label: string };

/** Places and settings you can jump to by name. Several words can lead to one place. */
export const JUMPS: { words: string[]; href: string; label: string }[] = [
	{ words: ['today', 'home'], href: '/', label: 'Home' },
	{ words: ['discover', 'explore', 'popular', 'trending', 'search'], href: '/discover', label: 'Discover' },
	{ words: ['shelves', 'library'], href: '/library', label: 'the Library' },
	{ words: ['tower', 'status', 'health'], href: '/tower', label: 'Tower' },
	{ words: ['jobs', 'tasks'], href: '/tower?tab=jobs', label: 'Tower › Jobs' },
	{ words: ['rules'], href: '/tower?tab=rules', label: 'Tower › Everyday rules' },
	{ words: ['calendar', 'coming up', 'tonight'], href: '/calendar', label: 'the Calendar' },
	{ words: ['requests', 'board'], href: '/requests', label: 'Requests' },
	{ words: ['downloads', 'queue'], href: '/downloads', label: 'Downloads' },
	{ words: ['history'], href: '/downloads/history', label: 'History' },
	{ words: ['settings'], href: '/settings', label: 'Settings' },
	{ words: ['subtitles', 'subs'], href: '/settings/subtitles', label: 'Settings › Subtitle languages' },
	{ words: ['sites', 'sources', 'indexers'], href: '/settings/sources', label: 'Settings › Search sites' },
	{ words: ['download apps', 'downloaders', 'qbittorrent', 'torrent client'], href: '/settings/downloaders', label: 'Settings › Download apps' },
	{ words: ['quality', 'pick rules', 'profiles'], href: '/settings/pick-rules', label: 'Settings › Quality rules' },
	{ words: ['folders', 'library folders', 'root folders'], href: '/settings/library-folders', label: 'Settings › Folders' },
	{ words: ['naming', 'rename'], href: '/settings/naming', label: 'Settings › File names' },
	{ words: ['users', 'family'], href: '/settings/users', label: 'Settings › People' },
	{ words: ['jellyfin', 'media servers', 'plex'], href: '/settings/media-servers', label: 'Settings › Glowfin and players' },
	{ words: ['backups', 'backup'], href: '/settings/backups', label: 'Settings › Backups' },
	{ words: ['schedules', 'jobs'], href: '/settings/schedules', label: 'Settings › How often jobs run' },
	{ words: ['remote access', 'remote'], href: '/settings/remote-access', label: 'Settings › Away from home' },
	{ words: ['appearance', 'theme', 'dark mode', 'light mode'], href: '/settings/appearance', label: 'Settings › Look and language' },
	{ words: ['logs'], href: '/settings/logs', label: 'Settings › Logs' },
	{ words: ['music settings'], href: '/settings/music', label: 'Settings › New music' },
	{ words: ['request settings', 'auto approve', 'auto-approve'], href: '/settings/requests', label: 'Settings › Request rules' }
];

const clean = (s: string) => s.trim().replace(/\s+/g, ' ');
const strip = (s: string) => clean(s.replace(/[?.!]+$/, ''));

/** ask reads the box and returns a command, or null when it is a plain search. */
export function ask(typed: string): AskCommand | null {
	const t = clean(typed);
	const low = t.toLowerCase();
	if (!low) return null;
	if (/^(pause|stop|hold)( all)?( the)? downloads?\b/.test(low)) return { kind: 'pause' };
	if (/^(resume|restart|unpause|start)( all)?( the)? downloads?\b/.test(low)) return { kind: 'resume' };
	if (/^(approve|accept|say yes to) (all|every|everything)( the)?( waiting)?( requests?| asks?)?$/.test(strip(low)) || /^approve (the )?(waiting )?requests$/.test(strip(low))) return { kind: 'approveAll' };
	let m = /^(?:restart|reboot|start) (?:the )?(.+?)(?: app)?$/i.exec(strip(t));
	if (m && strip(m[1])) return { kind: 'restart', q: strip(m[1]) };
	m = /^(?:get|find|look for|search for|grab) (?:the |all )?missing(?: episodes?| seasons?)?(?: for| of| in| from)? (.+)$/i.exec(t);
	if (m && strip(m[1])) return { kind: 'missing', q: strip(m[1]) };
	m = /^(?:get|ask for|request|download|add) (.+)$/i.exec(t);
	if (m && strip(m[1])) return { kind: 'get', q: strip(m[1]) };
	m = /^(?:why is|why's|why isn't|where is|where's|what happened to|status of|how is|how's) (.+?)(?: missing| not here| not on glowfin| not there| stuck| doing)?\s*\??$/i.exec(t);
	if (m && strip(m[1])) return { kind: 'why', q: strip(m[1]) };
	const word = strip(low);
	for (const j of JUMPS) if (j.words.includes(word)) return { kind: 'go', href: j.href, label: j.label };
	return null;
}

/** EXAMPLES are the "Things you can type" hints shown under the box. */
export const EXAMPLES: { text: string; does: string }[] = [
	{ text: 'get dune part three', does: 'Finds it so you can ask for it' },
	{ text: 'why is one piece missing?', does: 'Answers from its request' },
	{ text: 'pause downloads', does: 'Handy on game night' },
	{ text: 'approve all', does: 'Says yes to every waiting request' },
	{ text: 'restart jellyfin', does: 'Restarts a Tower app' },
	{ text: 'get missing for one piece', does: 'Looks for everything it is missing' },
	{ text: 'subtitles', does: 'Jumps to that setting' }
];

/** bestMatch finds the request whose name fits the words best: exact, then starts with, then contains. */
export function bestMatch<T extends { name: string }>(list: T[], q: string): T | undefined {
	const norm = (s: string) => s.toLowerCase().replace(/[^\p{L}\p{N} ]/gu, '').replace(/\s+/g, ' ').trim();
	const want = norm(q.replace(/\b(season|s)\s*\d+\b.*$/i, '').replace(/\b(episode|ep|e)\s*\d+\b.*$/i, '')) || norm(q);
	if (!want) return undefined;
	return list.find((x) => norm(x.name) === want) ?? list.find((x) => norm(x.name).startsWith(want)) ?? list.find((x) => norm(x.name).includes(want));
}

/** askStory says where a request stands, in one or two sentences. */
export function askStory(a: Ask): string {
	if (a.state === 'turned_down') return `${a.decided_by?.name ?? 'Someone'} said no${a.note ? `: “${a.note}”` : ''}.`;
	const placed = askLane(a, undefined);
	if (!placed) return '';
	const who = a.asked_by?.name ? `${a.asked_by.name} asked ${ago(a.asked_at, new Date())}.` : '';
	if (placed.lane === 'asked') return `It is waiting for a yes. ${who}`;
	if (placed.lane === 'landed') return `It landed ${ago(a.available_at, new Date())} and is on Glowfin.`;
	if (placed.lane === 'coming') return `It is downloading now. ${who}`;
	if (placed.lane === 'inspection') return 'It is downloaded and being checked and filed.';
	const next = a.step?.next_search ? ` Next try ${clock(new Date(a.step.next_search))}.` : '';
	return `${placed.trouble ?? `Angler is still looking: ${placed.line.replace(/\.$/, '')}.`}${next}`;
}
