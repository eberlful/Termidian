# Termidian

Eine Obsidian-inspirierte Terminal-Anwendung für lokale Markdown-Notizen, derzeit im Aufbau. Notizen können gelesen, bearbeitet, durchsucht und über Wiki-Links verknüpft werden; vollständige Obsidian-Kompatibilität wird nicht versprochen.

## Start

Voraussetzung ist Go 1.27.4 oder neuer. Die ursprünglich im Modul angegebene Version ist laut offizieller Go-Downloadliste stabil; sie wurde für die Entwicklung temporär installiert, da lokal keine Go-Toolchain vorhanden war.

```sh
go run ./cmd/termidian /pfad/zum/vault
# Ohne Pfad wird das aktuelle Arbeitsverzeichnis verwendet:
go run ./cmd/termidian
# Beispiel-Vault:
go run ./cmd/termidian ./testdata/vault
```

Alternativ `go build ./cmd/termidian` ausführen und die erzeugte Anwendung mit einem optionalen Vault-Pfad starten. Der Ordner muss existieren und lesbar sein. Notizen werden nur durch explizites Speichern verändert; neue Dateien und Ordner werden ausschließlich nach Eingabe ihres Pfades angelegt.

## Bedienung

- `j`/`k` oder Pfeiltasten: im Dateibaum navigieren bzw. in der Leseansicht scrollen; `Enter` öffnet die ausgewählte Datei.
- `Tab` oder `Shift+Tab`: Fokus zwischen Dateibaum und Leseansicht wechseln. Bei schmalen Terminals wird nur der fokussierte Bereich angezeigt.
- `Ctrl+O`: unscharfe Dateisuche (Zeichen in Reihenfolge); Pfeiltasten und `Enter` wählen, `Esc` schließt.
- `Ctrl+F`: Volltextsuche, optional mit einem exakten Tagfilter wie `wort #projekt` oder nur `#projekt`. Treffer enthalten Datei, Zeile und Ausschnitt; `Enter` öffnet die Datei.
- In der Leseansicht `l` für die auswählbaren Wiki-Links und `b` für Backlinks; beide sind auch über die Befehlspalette erreichbar. Mehrdeutige Links führen zur Auswahl. Fehlende Notizen werden nur nach Bestätigung angelegt; ihre Elternordner müssen bereits existieren. `![[Notiz]]` wird als Verweis, nicht als Einbettung behandelt.
- `e`: aktive Notiz bearbeiten; `Ctrl+S` oder **Speichern** in der Befehlspalette speichert. `Esc` wechselt zur Leseansicht.
- `Ctrl+N`: neue Notiz anlegen; **Neuer Ordner** und **Notiz umbenennen** in der Befehlspalette legen Ordner an bzw. benennen die aktive Notiz um. Pfade sind relativ zum Vault, Elternordner müssen existieren; Notizen benötigen die Endung `.md`. Vorhandene Ziele werden nie überschrieben. Eingehende Links werden beim Umbenennen nicht angepasst.
- `Ctrl+P`: durchsuchbare Befehlspalette, `?`: Hilfe, `Ctrl+Q`: Beenden. Bei ungespeicherten Änderungen fragt Termidian vor Dateiwechsel, Leseansicht, Umbenennen, externem Editor und Beenden nach Speichern, Verwerfen oder Abbrechen.
- **Externer Editor** in der Palette startet `$EDITOR` mit einer privaten temporären Kopie und pausiert dabei die TUI. Das Ergebnis wird anschließend in den eingebauten Editor übernommen und muss explizit gespeichert werden. `$EDITOR` kann Argumente und Anführungszeichen enthalten, wird aber nicht durch eine Shell ausgeführt. Bei Prozessfehlern oder nicht darstellbarem Ergebnis bleibt die Kopie erhalten; ihr Pfad wird angezeigt.
- `PgUp`/`PgDn`: seitenweise in der Leseansicht scrollen.

Markdown-Dateien (`.md`, unabhängig von Groß-/Kleinschreibung) werden rekursiv angezeigt. Versteckte Dateien und Ordner, darunter `.obsidian`, sowie symbolische Links innerhalb des Vaults werden übersprungen. Der Vault-Startpfad selbst darf kein symbolischer Link sein; seine übergeordneten Komponenten werden vom Betriebssystem aufgelöst. Fehler beim Lesen einzelner Ordner oder Dateien erscheinen in der Statuszeile. Noch nicht sichtbare leere Ordner werden nicht angezeigt. Konfigurierbare Ignorierregeln und Themes folgen später.

### Datensicherheit und aktuelle Grenzen

Beim Öffnen wird eine Dateiversion erfasst. Vor dem atomaren Ersetzen prüft Termidian Inhalt, Identität und Metadaten erneut; erkannte externe Änderungen oder Löschungen verhindern das Speichern und lassen den Editorinhalt unverändert. Die Speicherung verwendet eine temporäre Datei im selben Ordner, berücksichtigt Zugriffsrechte und synchronisiert Datei und Verzeichnis. Zwischen letzter Prüfung und Ersetzen kann ein anderes Programm trotzdem schreiben; Termidian verwendet keine exklusive Dateisperre. Fehler nach dem Ersetzen, etwa bei der Verzeichnissynchronisierung, melden einen ungewissen Speicherzustand; die lokale Fassung bleibt im Editor.

Der Textarea-Editor kann manche Dateien nicht verlustfrei darstellen, etwa solche mit Tabulatoren, CRLF oder zu vielen Zeilen. Solche Dateien werden zum Schutz vor Datenverlust nicht zur Bearbeitung geöffnet. Auch ein nicht verlustfrei darstellbares Ergebnis des externen Editors bleibt als temporäre Wiederherstellungskopie erhalten.

Bei einem Speicherkonflikt bleibt die lokale Fassung im Editor. Über **Speichern unter anderem Namen** kann sie als neue Datei gesichert werden; vorhandene Ziele werden nicht ersetzt. Alternativ lädt `Esc` oder **Externe Version laden** nach ausdrücklichem Verwerfen der lokalen Änderungen die Datei erneut. Termidian überwacht Vault-Verzeichnisse und bündelt Ereignisse: unveränderte geöffnete Notizen werden nach externen Änderungen neu geladen, lokale Änderungen führen zu einer Konfliktmeldung; Löschungen werden gesondert angezeigt. Schreibvorgänge werden weiter beim Speichern geprüft, auch wenn keine Watcher-Meldung eingetroffen ist. Bei Überwachungsfehlern wird eine Meldung angezeigt; wie bei jeder Dateisystemüberwachung können Ereignisse auf ungewöhnlichen oder entfernten Dateisystemen fehlen. Umbenennen prüft ebenfalls die Ausgangsversion und überschreibt das Ziel nicht; auch hier ist ein gleichzeitiger Fremdzugriff zwischen Prüfung und Umbenennung nicht ausgeschlossen.

## Entwicklung

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/termidian
```

Der Dateizugriff verwendet Unix-`openat` mit `O_NOFOLLOW` für jede Komponente und ist auf Linux und macOS ausgerichtet. Die CI-Konfiguration enthält Tests für beide Plattformen; Cross-Compilation ersetzt keine nativen Laufzeittests.

Wiki-Link-Auflösung: `[[Notiz]]` sucht exakt und unter Beachtung der Groß-/Kleinschreibung nach diesem Dateinamen im gesamten Vault; `[[Ordner/Notiz]]` bezeichnet einen Pfad relativ zum Vault-Wurzelordner. Die Endung `.md` kann weggelassen werden. Mehrdeutige Namen liefern alle Treffer statt einer willkürlichen Auswahl; Backlinks für ein mehrdeutiges Ziel erscheinen bei allen passenden Notizen. Überschriftenlinks mit `#` werden weder aufgelöst noch als Dateien angelegt. Die Erkennung ignoriert Wiki-Links und Tags in Inline-Code und Codeblöcken. Der Index liegt ausschließlich im Arbeitsspeicher.
