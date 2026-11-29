package markdown

import (
	"reflect"
	"testing"
)

func TestParseLinksAndTags(t *testing.T) {
	input := []byte("# Titel\n\n[[Notiz]] [[Ordner/Notiz|Anzeigetext]] ![[Bild]] #Ideen #größer/klein #ideen\n`[[Inline]] #inline`\n\n```md\n[[Block]] #block\n```\n\n    [[Eingerückt]] #code\n")
	got := Parse(input)
	want := []Link{{"Notiz", "Notiz", false}, {"Ordner/Notiz", "Anzeigetext", false}, {"Bild", "Bild", true}}
	if !reflect.DeepEqual(got.Links, want) {
		t.Fatalf("links: %#v", got.Links)
	}
	if !reflect.DeepEqual(got.Tags, []string{"#ideen", "#größer/klein"}) {
		t.Fatalf("tags: %#v", got.Tags)
	}
}
func TestEscapedAndIncomplete(t *testing.T) {
	got := Parse([]byte("\\[[ignored]] [[ok#abschnitt]] [[broken\n#valid\n"))
	if len(got.Links) != 1 || got.Links[0].Target != "ok#abschnitt" {
		t.Fatalf("links: %#v", got.Links)
	}
	if !reflect.DeepEqual(got.Tags, []string{"#valid"}) {
		t.Fatalf("tags: %#v", got.Tags)
	}
}
