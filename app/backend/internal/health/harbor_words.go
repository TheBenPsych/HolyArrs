package health

// Harbor only (gap check N5, Ben said yes 2026-12-17): health messages said
// "HolyArrs"; on Tower this app is called Harbor. Only done where Harbor is
// installed (the install sets HARBOR_ADDRESS), so HolyArrs's own tests and
// wording stay as they are.

import (
	"os"
	"strings"
)

var harborNamed = os.Getenv("HARBOR_ADDRESS") != ""

// harborWords puts Harbor's name in the messages, in place.
func harborWords(rs []Result) {
	if !harborNamed {
		return
	}
	for i := range rs {
		rs[i].Message = strings.ReplaceAll(rs[i].Message, "HolyArrs", "Harbor")
	}
}
