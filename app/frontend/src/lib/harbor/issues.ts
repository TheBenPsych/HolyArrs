// Harbor Issues and Stats tabs (Tower page, Ben said yes to all 8 pieces on
// 2026-12-17): the shapes Tower answers with, and the words the tabs use.

export interface Issue {
	key: string;
	level: 'red' | 'amber' | 'green';
	group: 'harbor' | 'site' | 'page';
	state: 'open' | 'stopped' | 'fixed' | 'hidden';
	title: string;
	text: string;
	did: string;
	tags: string[];
	count: number;
	count_word: string;
	hours: number[];
	first: string;
	last: string;
	href?: string;
	button?: string;
	hidden_until?: string;
	lines?: string[];
}

export interface IssuesAnswer {
	issues: Issue[];
	open: number;
	version: string;
	at: string;
}

export interface SiteRow { name: string; kind: string; label: string; tries: number; worked: number; refused: number; no_answer: number; rested: number; share: number }
export interface JobRow { name: string; kind: string; runs: number; failed: number; max_s: number; avg_s: number; limit_s?: number; over?: number }
export interface PageRow { name: string; path: string; opens: number; load_s: number; asks: number; asks_per_open: number; freezes: number; loops: number }
export interface StatsAnswer {
	range: '24h' | '7d' | '30d';
	open: number;
	new_today: number;
	log_errors: number;
	log_top: number;
	sites_ok: number;
	sites_all: number;
	freezes: number;
	freeze_page: string;
	sites: SiteRow[];
	jobs: JobRow[];
	checks: JobRow[];
	pages: PageRow[];
	downloads: { sent: number; finished: number; failed: number; imported: number; refused: number };
}

export type IssueChip = 'open' | 'harbor' | 'site' | 'page' | 'stopped' | 'hidden';

export const CHIP_WORDS: Record<IssueChip, string> = {
	open: 'Open', harbor: 'Harbor itself', site: 'Outside sites', page: 'Pages in your browser', stopped: 'Stopped', hidden: 'Hidden'
};

/** The issues a chip shows. */
export function issuesFor(all: Issue[], chip: IssueChip): Issue[] {
	switch (chip) {
		case 'open':
			return all.filter((i) => i.state === 'open');
		case 'stopped':
			return all.filter((i) => i.state === 'stopped' || i.state === 'fixed');
		case 'hidden':
			return all.filter((i) => i.state === 'hidden');
		default:
			return all.filter((i) => i.state === 'open' && i.group === chip);
	}
}

/** How many each chip holds (chips with none are not drawn, Open always is). */
export function chipCounts(all: Issue[]): { chip: IssueChip; n: number }[] {
	return (Object.keys(CHIP_WORDS) as IssueChip[])
		.map((chip) => ({ chip, n: issuesFor(all, chip).length }))
		.filter((c) => c.chip === 'open' || c.n > 0);
}

/** The green line under a stopped issue. */
export function stoppedWord(i: Issue): string {
	return i.state === 'fixed' ? 'Fixed in an update' : i.state === 'stopped' ? 'Stopped by itself' : '';
}

/** The page's name: how many things keep going wrong. */
export function issuesTitle(a: Pick<IssuesAnswer, 'issues'>): string {
	const n = issuesFor(a.issues, 'open').length;
	return !n ? 'Nothing keeps going wrong' : n === 1 ? 'One thing keeps going wrong' : `${n} things keep going wrong`;
}

/** "Harbor itself, log, warning, new today": where it was seen, in one line. */
export function tagLine(tags: string[]): string {
	return tags.map((t, i) => (i && !/^(Chrome|Firefox|Safari|Edge)/.test(t) ? t[0].toLowerCase() + t.slice(1) : t)).join(', ');
}

export function commas(n: number): string {
	return Math.round(n).toLocaleString('en-US');
}

/** Bar heights (0-100) for a 24-hour strip; a quiet hour still shows a sliver. */
export function bars(hours: number[]): number[] {
	const top = Math.max(1, ...hours);
	return hours.map((h) => (h > 0 ? Math.max(12, Math.round((h / top) * 100)) : 4));
}

/** The text Copy fix list puts on the clipboard: every open issue, ready to paste to Claude. */
export function fixList(a: IssuesAnswer, now = new Date()): string {
	const open = a.issues.filter((i) => i.state === 'open');
	const when = now.toLocaleString('en-US', { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' });
	const head = `Harbor issues, ${when} (Harbor ${a.version || 'version unknown'})`;
	if (!open.length) return `${head}\nNothing is open.`;
	const lines = open.map((i, n) => {
		const more = (i.lines ?? []).map((l) => `   ${l}`);
		return [`${n + 1}. ${i.title}: ${commas(i.count)} ${i.count_word}.`, `   ${i.text}`, ...more, `   What Harbor did: ${i.did}`].join('\n');
	});
	return [head, ...lines].join('\n');
}

/** Copies text. Tower's own address is plain http, where browsers hide the clipboard, so an old-style copy is tried next. */
export async function copyText(text: string): Promise<boolean> {
	try {
		if (navigator.clipboard && window.isSecureContext) {
			await navigator.clipboard.writeText(text);
			return true;
		}
	} catch {
		/* falls through to the old way */
	}
	try {
		const ta = document.createElement('textarea');
		ta.value = text;
		ta.setAttribute('readonly', '');
		ta.style.position = 'fixed';
		ta.style.opacity = '0';
		document.body.appendChild(ta);
		ta.select();
		const ok = document.execCommand('copy');
		ta.remove();
		return ok;
	} catch {
		return false;
	}
}

/** The share bar's tone: worked share under half is red, under 90% amber. */
export function shareTone(share: number): 'good' | 'warn' | 'bad' {
	return share < 50 ? 'bad' : share < 90 ? 'warn' : 'good';
}

export function secs(s: number): string {
	if (s < 10) return `${s.toFixed(1)} s`;
	if (s < 120) return `${Math.round(s)} s`;
	return `${Math.round(s / 60)} min`;
}

/** The Stats page's name: the first thing worth knowing. */
export function statsTitle(s: Pick<StatsAnswer, 'sites_ok' | 'sites_all' | 'freezes' | 'pages'>): string {
	const down = s.sites_all - s.sites_ok;
	if (down > 0) return down === 1 ? 'One outside site is not answering' : `${down} outside sites are not answering`;
	if (s.freezes) return s.freezes === 1 ? 'A page froze once' : `Pages froze ${commas(s.freezes)} times`;
	if (s.pages.some((p) => p.loops)) return 'A page keeps asking in a loop';
	return 'Everything runs on time';
}
