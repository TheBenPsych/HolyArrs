package importer

import "testing"

func TestHarborGrabbedGuessFilesAliasWithoutYear(t *testing.T) {
	tg := Target{LibraryPath: "/m", FolderName: "Demon Slayer (2020)", TitleID: 7, TitleName: "Demon Slayer -Kimetsu no Yaiba- The Movie: Mugen Train",
		Aliases: []string{"Kimetsu no Yaiba Movie Mugen Ressha-hen"}, Year: 2020, SlotIDs: []int64{1},
		ReleaseName: "[DB]Kimetsu no Yaiba Movie Mugen Ressha-hen_-_(Dual Audio_10bit_BD1080p_x265)"}
	c := []Candidate{{Path: "/d/[DB]Kimetsu no Yaiba Movie Mugen Ressha-hen_-_(Dual Audio_10bit_BD1080p_x265).mkv", Size: 4 << 30}}
	steps := Plan(c, tg)
	if len(steps) != 1 || steps[0].Method == "refuse" {
		t.Fatalf("grabbed alias without a year should be filed, got %+v", steps)
	}
	// Not a grab (a file dropped by hand): still too unsure.
	tg.ReleaseName = ""
	steps = Plan(c, tg)
	if len(steps) != 1 || steps[0].Method != "refuse" {
		t.Fatalf("without a grab the guess must stay refused, got %+v", steps)
	}
}
