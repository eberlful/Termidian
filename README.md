# Termidian

Eine Obsidian-inspirierte Terminal-Anwendung für Markdown-Notizen. Das Projekt befindet sich im Aufbau: Derzeit ist nur das TUI-Fundament verfügbar; Vaults und Dateibearbeitung sind noch nicht implementiert.

## Entwicklung

Voraussetzung ist Go 1.27.4 oder neuer. Diese ursprünglich im Modul angegebene Version ist laut offizieller Go-Downloadliste stabil; sie wurde für die Entwicklung temporär installiert, da lokal keine Go-Toolchain vorhanden war.

```sh
go run ./cmd/termidian
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/termidian
```

Im Terminal öffnet `Ctrl+P` die durchsuchbare Befehlspalette, `Tab` wechselt den Fokus, `?` zeigt die Hilfe und `Ctrl+Q` beendet die Anwendung. Die Palette wird mit Pfeiltasten und Enter bedient und mit Esc geschlossen. Bei schmalen Fenstern wird nur der fokussierte Bereich angezeigt.

Der geplante Vault-Pfad als CLI-Argument und die Verwendung des aktuellen Verzeichnisses ohne Argument werden erst mit der Vault-Funktion implementiert.
