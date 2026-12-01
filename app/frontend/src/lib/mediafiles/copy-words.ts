// Harbor's Choose a copy drawer (redesign 3, part 2; Ben approved the
// picture on 2026-11-30): each copy as "1080p · Web · dual audio" with the
// group, its size and how many share it, and one plain line saying why
// Harbor would pick it or why it skipped it.
import type { ReleaseView } from '#lib/core/types.ts';
import { keyReasons, resolutionWord } from './releases.ts';

const kindWord: Record<string, string> = { remux: 'Blu-ray Remux', bluray: 'Blu-ray', disc_image: 'Disc', web_dl: 'Web', web_rip: 'Web', tv: 'TV', dvd: 'DVD', telesync: 'Cinema copy', cam: 'Camera copy' };

/** copyHead is the bold part of a row: "1080p · Web · dual audio". */
export function copyHead(r: Pick<ReleaseView, 'read' | 'name'>): string {
	const x = r.read;
	if (!x) return r.name;
	const out: string[] = [];
	if (x.format) out.push(x.format.toUpperCase() + (x.lossless || x.bit_depth ? '' : x.bitrate ? ` ${x.bitrate}` : ''));
	if (x.resolution) out.push(resolutionWord(x.resolution));
	if (x.source && kindWord[x.source]) out.push(kindWord[x.source]);
	if (x.hdr?.includes('dv')) out.push('Dolby Vision');
	else if (x.hdr?.length) out.push('HDR');
	if ((x.languages?.length ?? 0) > 1) out.push('dual audio');
	if (x.atmos) out.push('Atmos');
	return out.length ? out.join(' · ') : r.name;
}

/** copyGroup is who made the copy, or "Unknown". */
export const copyGroup = (r: Pick<ReleaseView, 'read'>): string => r.read?.group || 'Unknown';

export type CopyTone = 'best' | 'ok' | 'no';

/** copyTone: the copy Harbor would pick, ones that pass, and skipped ones. */
export function copyTone(r: Pick<ReleaseView, 'outcome' | 'passed' | 'state'>): CopyTone {
	if (r.state === 'turned_down' || !r.passed || r.outcome === 'refused') return 'no';
	if (r.outcome === 'chosen') return 'best';
	return 'ok';
}

/** copyWhy is the one plain line under a copy. */
export function copyWhy(r: Pick<ReleaseView, 'outcome' | 'passed' | 'state' | 'reasons'>): string {
	if (r.state === 'turned_down') return 'You turned this one down, so Harbor never picks it.';
	const keys = keyReasons(r.reasons);
	const fail = keys.find((x) => x.effect === 'fail');
	const tone = copyTone(r);
	if (tone === 'no') return fail ? sentence(fail.text) : 'Your quality rule skips this one.';
	if (tone === 'best') return 'Matches your rule. Harbor would pick this one.';
	const hold = keys.find((x) => x.effect === 'hold');
	if (hold) return sentence(hold.text);
	const warn = keys.find((x) => x.effect === 'warn');
	return warn ? `Matches your rule. ${sentence(warn.text)}` : 'Matches your rule.';
}

function sentence(s: string): string {
	const t = s.trim();
	if (!t) return t;
	return t.charAt(0).toUpperCase() + t.slice(1) + (/[.!?]$/.test(t) ? '' : '.');
}

/** sharing says how many share a torrent ("842 sharing"); Usenet copies have none. */
export const sharing = (r: Pick<ReleaseView, 'seeders' | 'protocol'>): string => (r.seeders != null ? `${r.seeders.toLocaleString('en-US')} sharing` : r.protocol === 'usenet' ? 'Usenet' : '');
