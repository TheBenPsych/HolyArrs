package shows

// Harbor's find box on History (redesign 4, batch 3): it looks through
// everything Harbor ever did, not only the lines already on the screen.

import (
	"context"
	"strings"
	"unicode"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
)

// harborFindLike turns what was typed into a LIKE pattern: the words in their
// order with anything between them, so "spider man" finds "Spider-Man".
func harborFindLike(typed string) string {
	words := strings.FieldsFunc(typed, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	if len(words) == 0 {
		return ""
	}
	return "%" + strings.Join(words, "%") + "%"
}

// harborFind narrows f to what was typed: the Events of every title with that
// name (also its other names), and those whose own words have it.
func harborFind(ctx context.Context, db Queryer, f *database.EventFilter, typed string) error {
	like := harborFindLike(typed)
	if like == "" {
		return nil
	}
	rows, err := db.QueryContext(ctx, "SELECT id FROM titles WHERE name LIKE ? OR coalesce(original_name, '') LIKE ? OR aliases LIKE ? LIMIT 2000", like, like, like)
	if err != nil {
		return err
	}
	defer rows.Close()
	f.FindLike, f.FindTitles = like, []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		f.FindTitles = append(f.FindTitles, id)
	}
	return rows.Err()
}
