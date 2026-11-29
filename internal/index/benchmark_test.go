package index

import (
	"fmt"
	"testing"
)

func benchmarkDocuments() []Document {
	docs := make([]Document, 5000)
	for i := range docs {
		docs[i] = Document{Path: fmt.Sprintf("folder%02d/note%04d.md", i%50, i), Content: "# Project\nSome searchable text #topic\n"}
	}
	x := New()
	for _, d := range docs {
		x.Upsert(d.Path, []byte(d.Content+"[[note0001]]\n"))
	}
	return x.Snapshot()
}
func BenchmarkBacklinks5000(b *testing.B) {
	docs := benchmarkDocuments()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Backlinks("folder01/note0001.md", docs)
	}
}
func BenchmarkSearch5000(b *testing.B) {
	docs := benchmarkDocuments()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Search(docs, "searchable", "#topic")
	}
}
