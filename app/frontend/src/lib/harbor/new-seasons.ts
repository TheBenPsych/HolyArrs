// "New seasons Harbor added for you" on Home (redesign 3, part 1, picked
// later): seasons a show Harbor already follows got, which Harbor started
// getting by itself. Undo stops getting that season.

export interface NewSeason {
	title_id: number;
	name: string;
	art?: string;
	season: number;
	label: string;
	added_at: string;
}

/** newSeasonWords is the line under the name: "Season 3 · added 2 days ago". */
export function newSeasonWords(s: Pick<NewSeason, 'season' | 'label' | 'added_at'>, now: Date): string {
	const name = s.label && !/^season \d+$/i.test(s.label) ? `Season ${s.season}: ${s.label}` : `Season ${s.season}`;
	const days = Math.floor((now.getTime() - Date.parse(s.added_at)) / 86_400_000);
	const when = !Number.isFinite(days) ? '' : days <= 0 ? 'added today' : days === 1 ? 'added yesterday' : `added ${days} days ago`;
	return [name, when].filter(Boolean).join(' · ');
}
