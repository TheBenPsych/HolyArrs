// Harbor's plain quality rule (redesign 3, part 5; Ben approved the picture
// on 30 Nov 2026): instead of points like +1500, each thing gets Prefer,
// Fine, Avoid or Never. TRaSH Guides' real scores stay underneath: a thing
// already preferred keeps its score, and only a change picks +100 or -100.
// Upgrades are the old "Good enough" step in plain words. Plain logic only.
import type { PickRulesBody } from '#lib/downloads/index.ts';

export type Want = 'prefer' | 'fine' | 'avoid' | 'never';
export const WANTS: [Want, string][] = [
	['prefer', 'Prefer'],
	['fine', 'Fine'],
	['avoid', 'Avoid'],
	['never', 'Never']
];

/** wantOf says how a rule treats one trait today. */
export function wantOf(body: Pick<PickRulesBody, 'traits' | 'never'>, trait: string): Want {
	if (body.never.includes(trait)) return 'never';
	const p = body.traits.find((t) => t.trait === trait)?.points ?? 0;
	return p > 0 ? 'prefer' : p < 0 ? 'avoid' : 'fine';
}

/** setWant changes one trait in place, keeping a score that already points the same way. */
export function setWant(body: Pick<PickRulesBody, 'traits' | 'never'>, trait: string, want: Want): void {
	const i = body.traits.findIndex((t) => t.trait === trait);
	const had = i >= 0 ? body.traits[i].points : 0;
	body.never = body.never.filter((t) => t !== trait);
	if (want === 'never' || want === 'fine') {
		if (i >= 0) body.traits.splice(i, 1);
		if (want === 'never') body.never.push(trait);
		return;
	}
	const points = want === 'prefer' ? (had > 0 ? had : 100) : had < 0 ? had : -100;
	if (i >= 0) body.traits[i].points = points;
	else body.traits.push({ trait, points });
}

/** The traits the plain list shows: every one the rule mentions, preferred first, then avoided, then never. */
export function shownTraits(body: Pick<PickRulesBody, 'traits' | 'never'>): string[] {
	const order: Record<Want, number> = { prefer: 0, fine: 1, avoid: 2, never: 3 };
	const all = [...new Set([...body.traits.map((t) => t.trait), ...body.never])];
	return all.sort((a, b) => order[wantOf(body, a)] - order[wantOf(body, b)]);
}

/** The allowed steps, best first. */
export function allowedBest(body: Pick<PickRulesBody, 'steps'>): string[] {
	return body.steps.filter((s) => s.allowed).map((s) => s.quality).reverse();
}

/** Upgrades are on while the "stop at" step is above the lowest allowed one. */
export function upgradesOn(body: Pick<PickRulesBody, 'steps' | 'good_enough_at'>): boolean {
	const best = allowedBest(body);
	return best.length > 1 && best.indexOf(body.good_enough_at) >= 0 && best.indexOf(body.good_enough_at) < best.length - 1;
}

/** Turning upgrades on stops at the best allowed step; off stops at the lowest, so the first copy stays. */
export function setUpgrades(body: Pick<PickRulesBody, 'steps' | 'good_enough_at'>, on: boolean): void {
	const best = allowedBest(body);
	if (!best.length) return;
	body.good_enough_at = on ? best[0] : best[best.length - 1];
}

/** Whether 4K is allowed in this rule. */
export function fourKOn(body: Pick<PickRulesBody, 'steps'>): boolean {
	return body.steps.some((s) => s.allowed && /2160|4k|uhd/i.test(s.quality));
}
