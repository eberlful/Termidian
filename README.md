# Termidian

Eine Obsidian-inspirierte Terminal-Anwendung für lokale Markdown-Notizen, derzeit im Aufbau. Der aktuelle Stand öffnet Vaults **nur lesend**. Bearbeiten, Wiki-Links, Backlinks und Volltextsuche sind noch nicht implementiert; vollständige Obsidian-Kompatibilität wird nicht versprochen.

## Start

Voraussetzung ist Go 1.27.4 oder neuer. Die ursprünglich im Modul angegebene Version ist laut offizieller Go-Downloadliste stabil; sie wurde für die Entwicklung temporär installiert, da lokal keine Go-Toolchain vorhanden war.

```sh
go run ./cmd/termidian /pfad/zum/vault
# Ohne Pfad wird das aktuelle Arbeitsverzeichnis verwendet:
go run ./cmd/termidian
# Beispiel-Vault:
go run ./cmd/termidian ./testdata/vault
```

Alternativ `go build ./cmd/termidian` ausführen und die erzeugte Anwendung mit einem optionalen Vault-Pfad starten. Der Ordner muss existieren und lesbar sein. Termidian verändert im aktuellen Stand keine Vault-Dateien.

## Bedienung

- `j`/`k` oder Pfeiltasten: im Dateibaum navigieren bzw. in der Leseansicht scrollen; `Enter` öffnet die ausgewählte Datei.
- `Tab` oder `Shift+Tab`: Fokus zwischen Dateibaum und Leseansicht wechseln. Bei schmalen Terminals wird nur der fokussierte Bereich angezeigt.
- `Ctrl+O`: unscharfe Dateisuche (Zeichen in Reihenfolge); Pfeiltasten und `Enter` wählen, `Esc` schließt.
- `Ctrl+P`: durchsuchbare Befehlspalette, `?`: Hilfe, `Ctrl+Q`: Beenden.
- `PgUp`/`PgDn`: seitenweise in der Leseansicht scrollen.

Markdown-Dateien (`.md`, unabhängig von Groß-/Kleinschreibung) werden rekursiv angezeigt. Versteckte Dateien und Ordner, darunter `.obsidian`, sowie symbolische Links innerhalb des Vaults werden übersprungen. Der Vault-Startpfad selbst darf kein symbolischer Link sein; seine übergeordneten Komponenten werden vom Betriebssystem aufgelöst. Fehler beim Lesen einzelner Ordner oder Dateien erscheinen in der Statuszeile. Noch nicht sichtbare leere Ordner werden nicht angezeigt. Konfigurierbare Ignorierregeln und Themes folgen später.

## Entwicklung

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/termidian
```

Der Dateizugriff verwendet Unix-`openat` mit `O_NOFOLLOW` für jede Komponente und ist auf Linux und macOS ausgerichtet. Die CI-Konfiguration enthält Tests für beide Plattformen; Cross-Compilation ersetzt keine nativen Laufzeittests.
