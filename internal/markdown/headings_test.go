package markdown

import (
	"reflect"
	"testing"
)

func TestHeadings(t *testing.T) {
	src := "# Titel\n\n## Gleich\n```md\n# Versteckt\n```\n\nGleich\n------\n\n## Gleich\n"
	want := []Heading{{1, 1, "Titel"}, {2, 3, "Gleich"}, {2, 8, "Gleich"}, {2, 11, "Gleich"}}
	if got := Headings([]byte(src)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
