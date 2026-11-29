# Termidian

Eine Obsidian-inspirierte Terminal-Anwendung für lokale Markdown-Notizen, derzeit im Aufbau. Notizen können gelesen, bearbeitet, durchsucht und über Wiki-Links verknüpft werden; vollständige Obsidian-Kompatibilität wird nicht versprochen.

## Installation und Start

Für den Bau aus dem Quelltext ist Go 1.27.4 oder neuer erforderlich. Die ursprünglich im Modul angegebene Version ist laut offizieller Go-Downloadliste stabil; sie wurde für die Entwicklung temporär installiert, da lokal keine Go-Toolchain vorhanden war.

Alternativ kann nach Veröffentlichung eines Releases das passende `tar.gz` für `linux` oder `darwin` und `amd64` oder `arm64` aus den [GitHub-Releases](https://github.com/eberlful/Termidian/releases) heruntergeladen werden. Beispiel für Linux AMD64 (`VERSION` durch ein veröffentlichtes Tag ersetzen):

```sh
VERSION=v1.0.0
ARCHIVE="termidian_${VERSION#v}_linux_amd64.tar.gz"
BASE="https://github.com/eberlful/Termidian/releases/download/$VERSION"
curl -fLO "$BASE/$ARCHIVE"
curl -fLO "$BASE/checksums.txt"
awk -v name="$ARCHIVE" '$2 == name {print}' checksums.txt | shasum -a 256 -c - && \
  tar -xzf "$ARCHIVE" && \
  ./termidian /pfad/zum/vault
```

Das Beispiel setzt ein tatsächlich veröffentlichtes Release voraus. Für macOS bzw. ARM64 die Plattform im Archivnamen anpassen. Das Archiv enthält das ausführbare Programm und diese README.

```sh
go run ./cmd/termidian /pfad/zum/vault
# Ohne Pfad wird das aktuelle Arbeitsverzeichnis verwendet:
go run ./cmd/termidian
# Beispiel-Vault:
go run ./cmd/termidian ./testdata/vault
```

Alternativ `go build ./cmd/termidian` ausführen und die erzeugte Anwendung mit einem optionalen Vault-Pfad starten. Der Ordner muss existieren und lesbar sein. Notizen werden nur durch explizites Speichern verändert; neue Dateien und Ordner werden ausschließlich nach Eingabe ihres Pfades angelegt.

## Schnellnotizen aus der Shell

```sh
termidian capture --vault /pfad/zum/vault 'Checkliste ergänzen'
git diff --stat | termidian capture --vault /pfad/zum/vault
```

Ohne `--vault` wird das Arbeitsverzeichnis verwendet. Jeder Aufruf legt eine eigene Markdown-Datei mit zufälligem Namen unter `Inbox/` an und gibt ihren relativen Pfad aus. Der Ordner wird bei Bedarf erstellt; bestehende Dateien werden nicht überschrieben. Leere Eingaben und die Kombination aus Textargument und nichtleerer Standardeingabe werden abgelehnt. Die konfigurierte Ordner-Ausschlussliste gilt auch hier.

## Bedienung

- `j`/`k` oder Pfeiltasten: im Dateibaum navigieren bzw. in der Leseansicht scrollen. Markierte Markdown-Dateien erscheinen direkt als Vorschau; `Enter` wechselt zur Leseansicht der Datei.
- `Tab` oder `Shift+Tab`: Fokus zwischen Dateibaum und Leseansicht wechseln. Bei schmalen Terminals wird nur der fokussierte Bereich angezeigt.
- `Ctrl+O`: unscharfe Dateisuche (Zeichen in Reihenfolge); Pfeiltasten und `Enter` wählen, `Esc` schließt.
- `Ctrl+F`: Volltextsuche, optional mit einem exakten Tagfilter wie `wort #projekt` oder nur `#projekt`. Treffer enthalten Datei, Zeile und Ausschnitt; `Enter` öffnet die Datei.
- `t` oder **Tags anzeigen** in der Befehlspalette öffnet eine Übersicht der Tags mit Anzahl der zugehörigen Notizen. `Enter` zeigt die Notizen zu einem Tag; `Esc` führt zurück. Tags der geöffneten Notiz erscheinen zusätzlich neben ihrem Pfad in der Leseansicht. Gezählt werden gespeicherte Notizen; Tags in Code werden ignoriert.
- In der Leseansicht `l` für die auswählbaren Wiki-Links und `b` für Backlinks; beide sind auch über die Befehlspalette erreichbar. Mehrdeutige Links führen zur Auswahl. Fehlende Notizen werden nur nach Bestätigung angelegt; ihre Elternordner müssen bereits existieren. `![[Notiz]]` wird als Verweis, nicht als Einbettung behandelt.
- `e`: aktive Notiz bearbeiten; `Ctrl+S` oder **Speichern** in der Befehlspalette speichert. `Esc` wechselt zur Leseansicht.
- `Ctrl+N`: neue Notiz anlegen; **Neuer Ordner** und **Notiz umbenennen** in der Befehlspalette legen Ordner an bzw. benennen die aktive Notiz um. Pfade sind relativ zum Vault, Elternordner müssen existieren; Notizen benötigen die Endung `.md`. Vorhandene Ziele werden nie überschrieben. Eingehende Links werden beim Umbenennen nicht angepasst.
- **Gliederung** in der Befehlspalette zeigt die Überschriften der geladenen Notiz nach Ebene und erlaubt die Filterung per Texteingabe. `Enter` springt zur gewählten Quellzeile, `Esc` schließt ohne Sprung. Die Gliederung steht in der Leseansicht bereit und berücksichtigt ATX- und Setext-Überschriften, nicht aber Codeblöcke.
- **Änderungen vergleichen** zeigt während der Bearbeitung die aktuelle Datei auf der Platte gegenüber der lokalen Editorfassung. `-` kennzeichnet die Dateisystem-, `+` die Editorseite; Pfeiltasten und `PgUp`/`PgDn` scrollen, `Esc` schließt den Vergleich. Eine extern gelöschte Datei wird gesondert gemeldet. Der Vergleich ist eine Momentaufnahme und ändert weder Datei noch Editorpuffer. Bei sehr großen Änderungen werden beide vollständigen Fassungen statt einer zeilenweisen Zuordnung angezeigt; es erfolgt kein Merge.
- **Offene Aufgaben** in der Befehlspalette listet gespeicherte `- [ ]`-Aufgaben mit Datei und Zeile. Ein optionaler exakter `#tag` filtert nach Tags der jeweiligen Notiz; Codeblöcke und erledigte Aufgaben werden ignoriert. Die Liste ist rein lesend; Änderungen erfolgen im Editor.
- **Kanbanboard** in der Befehlspalette zeigt gespeicherte Aufgaben vaultweit in „Offen“ (`- [ ]`), „In Arbeit“ (`- [/]`) und „Erledigt“ (`- [x]`). Mit ←/→ die Spalte und ↑/↓ die Aufgabe auswählen; `H`/`L` verschieben sie in die benachbarte Spalte und speichern den Status direkt in der Notiz. Enter öffnet die Fundstelle. Code- und HTML-Blöcke werden ignoriert. Ungespeicherte Änderungen oder zwischenzeitlich geänderte Dateien werden nicht überschrieben.
- **Links prüfen** listet fehlende und mehrdeutige Wiki-Linkziele mit Quelle und Zeile als Hinweise. Absichtliche Platzhalter können ebenfalls erscheinen. Nicht unterstützte Ziele wie Überschriftenlinks werden nicht beurteilt; Dateien werden weder angelegt noch geändert.
- `Enter` auf einer Aufgabe oder einem Link-Hinweis öffnet die Fundstelle als Markdown-Quelltext in der Leseansicht, damit Quellzeilen auch bei unterschiedlich gerendertem Markdown eindeutig bleiben. Beim erneuten Öffnen der Notiz erscheint wieder die gerenderte Ansicht.
- **Zurück** und **Vorwärts** in der Befehlspalette navigieren durch bewusst geöffnete Notizen und stellen die jeweilige Leseposition wieder her. Der Verlauf gilt nur für die laufende Sitzung; Dateibaum-Vorschauen erzeugen keine Einträge.
- `Ctrl+P`: durchsuchbare Befehlspalette, `?`: Hilfe, `Ctrl+Q`: Beenden. Bei ungespeicherten Änderungen fragt Termidian vor Dateiwechsel, Leseansicht, Umbenennen, externem Editor und Beenden nach Speichern, Verwerfen oder Abbrechen.
- **Externer Editor** in der Palette startet `$EDITOR` mit einer privaten temporären Kopie und pausiert dabei die TUI. Das Ergebnis wird anschließend in den eingebauten Editor übernommen und muss explizit gespeichert werden. `$EDITOR` kann Argumente und Anführungszeichen enthalten, wird aber nicht durch eine Shell ausgeführt. Bei Prozessfehlern oder nicht darstellbarem Ergebnis bleibt die Kopie erhalten; ihr Pfad wird angezeigt.
- `PgUp`/`PgDn`: seitenweise in der Leseansicht scrollen.

Markdown-Dateien (`.md`, unabhängig von Groß-/Kleinschreibung) werden rekursiv angezeigt. Versteckte Dateien und Ordner, darunter `.obsidian`, sowie symbolische Links innerhalb des Vaults werden übersprungen. Der Vault-Startpfad selbst darf kein symbolischer Link sein; seine übergeordneten Komponenten werden vom Betriebssystem aufgelöst. Fehler beim Lesen einzelner Ordner oder Dateien erscheinen in der Statuszeile. Noch nicht sichtbare leere Ordner werden nicht angezeigt.

## Konfiguration

Termidian liest beim Start optional `termidian/config.toml` unter `os.UserConfigDir`: unter Linux typischerweise `$XDG_CONFIG_HOME/termidian/config.toml` bzw. `~/.config/termidian/config.toml`, unter macOS `~/Library/Application Support/termidian/config.toml`. Ohne Datei gelten die unten gezeigten Standardwerte; Termidian erstellt keine Konfiguration ungefragt und schreibt keine Konfiguration in den Vault.

```toml
theme = "dark"       # dark, light oder notty (Markdown ohne Farben)
ignore_dirs = []      # z. B. ["Archiv", "node_modules"]
```

`ignore_dirs` enthält Ordnernamen, keine Pfade oder Glob-Muster. Namen gelten auf jeder Ebene des Vaults; zum Schutz auf Dateisystemen mit abweichender Groß-/Kleinschreibung und Unicode-Normalisierung werden sie konservativ unabhängig von Groß-/Kleinschreibung und Unicode-Normalform verglichen. Versteckte Ordner und Dateien, insbesondere `.obsidian`, werden immer ignoriert. Die Regeln gelten sowohl für den Dateizugriff als auch für die Dateisystemüberwachung. Änderungen an der Konfiguration erfordern einen Neustart; unbekannte Schlüssel und ungültige Werte werden mit einem Fehler gemeldet.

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

Der Dateizugriff verwendet Unix-`openat` mit `O_NOFOLLOW` für jede Komponente und ist auf Linux und macOS ausgerichtet. Die CI-Konfiguration führt Tests einschließlich PTY- und Race-Tests auf Linux und macOS aus. Lokal wurden Linux AMD64 nativ getestet und alle vier Zielplattformen gebaut; macOS und ARM64 wurden lokal nicht nativ ausgeführt. Cross-Compilation ersetzt keine nativen Laufzeittests.

Ein Tag der Form `v*` startet `.github/workflows/release.yml`. GoReleaser 2.20.3 baut CGO-freie Archive für Linux und macOS auf AMD64 und ARM64 und erzeugt `checksums.txt`. Lokal lässt sich der Prozess mit installiertem [GoReleaser 2.20.3](https://goreleaser.com/install/) ohne Veröffentlichung prüfen:

```sh
goreleaser check
goreleaser release --snapshot --clean --skip=publish
(cd dist && shasum -a 256 -c checksums.txt)
```

Die künstlichen Benchmarks für je 5.000 Notizen lassen sich mit `go test ./internal/index ./internal/tui -run '^$' -bench '5000' -benchmem` wiederholen. Sie ersetzen keine Messung mit einem realen Vault.

Wiki-Link-Auflösung: `[[Notiz]]` sucht exakt und unter Beachtung der Groß-/Kleinschreibung nach diesem Dateinamen im gesamten Vault; `[[Ordner/Notiz]]` bezeichnet einen Pfad relativ zum Vault-Wurzelordner. Die Endung `.md` kann weggelassen werden. Mehrdeutige Namen liefern alle Treffer statt einer willkürlichen Auswahl; Backlinks für ein mehrdeutiges Ziel erscheinen bei allen passenden Notizen. Überschriftenlinks mit `#` werden weder aufgelöst noch als Dateien angelegt. Die Erkennung ignoriert Wiki-Links und Tags in Inline-Code und Codeblöcken. Der Index liegt ausschließlich im Arbeitsspeicher.
