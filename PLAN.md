# Termidian – Implementierungsplan für Coding-Agenten

## 1. Auftrag

Implementiere **Termidian**, eine Obsidian-inspirierte Anwendung für Markdown-Notizen im Terminal. Verwende **Go**, **Bubble Tea** für die TUI und **Lip Gloss** für Layout und Styling. Die Anwendung muss für **macOS und Linux**, jeweils **AMD64 und ARM64**, gebaut werden können.

Arbeite den Plan in Etappen ab. Halte die Anwendung nach jeder Etappe ausführbar und teste Änderungen. Markiere erledigte Aufgaben in diesem Dokument. Implementiere zunächst den MVP, nicht sämtliche später genannten Erweiterungen.

## 2. Ausgangslage

- Modulpfad: `github.com/eberlful/Termidian`
- `main.go` enthält bislang nur eine Begrüßung.
- `README.md` enthält eine kurze Projektbeschreibung.
- `go.mod` nennt aktuell `go 1.27.4`. Prüfe vor der Implementierung, ob diese Toolchain verfügbar und beabsichtigt ist. Falls nicht, lege eine verfügbare, unterstützte stabile Mindestversion fest und dokumentiere die Entscheidung.

## 3. Produktprinzipien

- Ein **Vault** ist ein lokaler Ordner mit Markdown-Dateien.
- Markdown-Dateien bleiben die maßgebliche Datenquelle; keine proprietäre Datenbank voraussetzen.
- Bestehende Vaults ohne Import oder Konvertierung öffnen können.
- Obsidian-kompatible Kernfunktionen anbieten, ohne vollständige Obsidian-Kompatibilität zu versprechen.
- Tastaturzentrierte Bedienung und eine durchsuchbare Befehlspalette vorsehen.
- Keine lokalen oder externen Änderungen still überschreiben.
- `.obsidian` und unbekannte Dateien unangetastet lassen.
- Keine Netzwerkverbindung für die Kernfunktionen benötigen.

### Nicht im MVP

- Plugin-System und Obsidian-Plugins
- Eigene Cloud-Synchronisation
- Canvas und interaktive Graphansicht
- Vollständige Markdown-/Obsidian-Erweiterungskompatibilität
- Vollwertiger Code-Editor mit Syntaxhervorhebung und Vim-Modi
- Automatisches Aktualisieren aller Links beim Umbenennen
- Gerenderte Notiz- und Bildeinbettungen

## 4. Technischer Stack

| Bereich | Vorgabe / Vorschlag |
| --- | --- |
| Sprache | Go, unterstützte stabile Version |
| Ereignisverarbeitung und TUI | Bubble Tea |
| Styling und Layout | Lip Gloss |
| UI-Komponenten | Bubbles: Liste, Eingabe, Viewport, einfache Textarea |
| Markdown-Darstellung | Glamour |
| Markdown-Analyse | Goldmark mit eigener Wiki-Link-Erkennung |
| Dateisystemüberwachung | fsnotify |
| Konfiguration | TOML |
| Tests | Go `testing`, temporäre Vaults, Modelltests |
| CI und Releases | GitHub Actions, GoReleaser |

Wähle zueinander kompatible Hauptversionen der Charm-Bibliotheken. Prüfe deren APIs anhand der tatsächlich eingebundenen Versionen. Versioniere Abhängigkeiten über `go.mod` und `go.sum`. Vermeide CGO möglichst vollständig.

## 5. Architektur

Trenne TUI, Anwendungslogik und Dateizugriff. Fachlogik darf nicht von Lip-Gloss-Styles oder Terminalzuständen abhängen.

```text
cmd/
  termidian/
    main.go

internal/
  app/              # Start, Abhängigkeiten, Anwendungsaktionen
  tui/
    model.go        # Zentrales Bubble-Tea-Modell
    update.go       # Nachrichten und Zustandswechsel
    view.go         # Layout
    keys.go         # Tastenkürzel
    theme.go        # Lip-Gloss-Stile
    components/     # Dateibaum, Editor, Suche, Palette
  vault/            # Lesen, Schreiben, Anlegen, Umbenennen
  markdown/         # Parsing, Wiki-Links, Tags
  index/            # Dokumente und Rückverweise
  search/           # Dateisuche und Volltext
  watcher/          # Externe Dateiänderungen
  config/           # Laden und Speichern der Einstellungen

testdata/
  vault/
```

Lege Pakete erst an, wenn sie gebraucht werden. Vermeide leere Platzhalterpakete und unnötige Abstraktionen.

### Bubble-Tea-Regeln

- Das zentrale Modell verwaltet aktive Datei, Fokus, Ansichten, Dialoge und Fenstergröße.
- Komponenten verwalten ihren eigenen lokalen Zustand.
- `Update` darf nicht durch Dateizugriffe, Indexierung oder große Suchläufe blockieren.
- Verwende `tea.Cmd` und typisierte Ergebnisnachrichten für Hintergrundarbeit.
- Verwerfe veraltete Such- und Ladeergebnisse anhand einer Anfrage-ID.
- Hintergrundarbeit verändert den UI-Zustand nicht direkt.
- Fehler werden in der Oberfläche angezeigt; die Anwendung darf daran nicht unkontrolliert abbrechen.
- Beim Beenden Ressourcen schließen und den Terminalzustand zuverlässig wiederherstellen.

## 6. Oberfläche und Bedienung

```text
┌─ Termidian · Mein Vault ───────────────────────────────────────┐
│ Dateien             │ Willkommen.md                           │
│                     │                                         │
│ ▾ Projekte          │ # Willkommen                            │
│   Termidian.md      │                                         │
│ ▾ Wissen            │ Notizen mit [[Wiki-Links]].              │
│   Go.md             │                                         │
│   Terminal.md       │ #ideen #entwicklung                     │
│                     │                                         │
├─────────────────────┴─────────────────────────────────────────┤
│ LESEN · Willkommen.md · Gespeichert       Ctrl+P: Befehle      │
└───────────────────────────────────────────────────────────────┘
```

### Ansichten

- Dateibaum für Ordner und Markdown-Dateien
- Leseansicht mit Markdown-Darstellung und auswählbaren Links
- Bearbeitungsansicht für Markdown-Quelltext
- Dateisuche und Volltextsuche
- Befehlspalette
- Backlinks zur aktiven Notiz
- Hilfe mit Tastenkürzeln

Bei schmalen Terminals nur eine Hauptansicht anzeigen. Seitenleisten müssen ausblendbar sein. Berücksichtige sichtbare Zeichenbreiten statt Byte-Längen sowie ANSI-Sequenzen bei Layoutberechnungen.

### Vorgeschlagene Standardbelegung

| Aktion | Taste |
| --- | --- |
| Befehlspalette | `Ctrl+P` |
| Datei schnell öffnen | `Ctrl+O` |
| Volltextsuche | `Ctrl+F` |
| Neue Notiz | `Ctrl+N` |
| Speichern | `Ctrl+S` |
| Fokus wechseln | `Tab` / `Shift+Tab` |
| Zurück / Dialog schließen | `Esc` |
| Beenden | `Ctrl+Q` |

In der Leseansicht zusätzlich `j`/`k` für Navigation und `e` zum Bearbeiten anbieten. Im Editor dürfen druckbare Zeichen nicht als globale Befehle abgefangen werden.

`Ctrl+S` kann durch Terminal-Flusskontrolle belegt sein. Speichern muss deshalb ebenfalls über die Befehlspalette erreichbar sein. Alle wesentlichen Aktionen sollen über die Palette zugänglich sein.

## 7. Fachliche Anforderungen

### 7.1 Vault und Dateien

- Start über `termidian /pfad/zum/vault`.
- Ohne Pfad den aktuellen Arbeitsordner verwenden und dieses Verhalten dokumentieren.
- Nicht existierende oder unlesbare Vaults mit verständlichem Fehler ablehnen.
- Markdown-Dateien rekursiv auflisten; Nicht-Markdown-Dateien nicht als Notizen behandeln.
- Notizen und Ordner anlegen sowie Dateien umbenennen können.
- Versteckte und konfigurierte Verzeichnisse ignorieren.
- `.obsidian` nicht verändern.
- Pfade auf den Vault begrenzen und Pfad-Traversal verhindern.
- Symlinks im MVP nicht verfolgen; auch Schreibziele und übergeordnete Verzeichnisse prüfen.
- Vorhandene Dateien nicht ohne ausdrückliche Bestätigung überschreiben.
- Bei Umbenennungen darauf hinweisen, dass eingehende Links im MVP nicht automatisch angepasst werden.

### 7.2 Lesen und Bearbeiten

- Überschriften, Listen, Tabellen und Codeblöcke darstellen.
- Zwischen Lesen und Bearbeiten wechseln.
- Für den MVP eine einfache Bubbles-Textarea verwenden.
- Explizites Speichern anbieten und ungespeicherte Änderungen deutlich markieren.
- Beim Dateiwechsel und Beenden mit Änderungen die Optionen Speichern, Verwerfen und Abbrechen anbieten.
- Optional `$EDITOR` starten; dafür die TUI kontrolliert pausieren und danach die Datei neu laden.
- Beim externen Editor zuerst ungespeicherte lokale Änderungen klären und Prozessfehler anzeigen.

### 7.3 Wiki-Links

Im MVP unterstützen:

```markdown
[[Notiz]]
[[Ordner/Notiz]]
[[Notiz|Anzeigetext]]
```

- Links in der Leseansicht auswählen und öffnen können.
- Fehlende Zielnotizen nur nach Bestätigung anlegen.
- Mehrdeutige Dateinamen durch eine Auswahl auflösen, nicht willkürlich entscheiden.
- Backlinks für die aktive Notiz anzeigen.
- Linkauflösungsregeln für pfadlose und pfadbasierte Ziele dokumentieren und testen.
- Wiki-Link-Syntax in Codeblöcken und Inline-Code nicht als aktive Verknüpfung behandeln.
- `![[Notiz]]` im MVP höchstens als Verweis anzeigen, nicht als eingebetteten Inhalt.
- Überschriftenlinks wie `[[Notiz#Abschnitt]]` als spätere Erweiterung behandeln und nicht als Dateinamen anlegen.

### 7.4 Suche und Tags

- Unscharfe Dateinamensuche für schnelles Öffnen.
- Volltextsuche mit Dateiname, Zeilennummer und Ausschnitt pro Fundstelle.
- Tags außerhalb von Codeblöcken und Inline-Code erkennen.
- Einfachen Filter nach `#tag` anbieten.
- Index zunächst im Arbeitsspeicher halten und beim Start aufbauen.
- Nach Dateiänderungen nur betroffene Dokumente neu indexieren.
- Keine persistente Datenbank einführen, bevor Messungen einen Bedarf zeigen.

### 7.5 Konfiguration

- Benutzerkonfiguration unter einem plattformgerechten Konfigurationspfad ablegen, beispielsweise über `os.UserConfigDir`.
- Für den MVP Theme und ignorierte Verzeichnisse konfigurierbar machen.
- Ohne Konfigurationsdatei mit sinnvollen Standardwerten starten.
- Ungültige Konfiguration verständlich melden.
- Keine Konfigurationsdateien ungefragt in bestehende Vaults schreiben.

## 8. Datensicherheit

Diese Anforderungen gehören zum MVP, nicht erst zur Release-Politur.

### Atomare Schreibvorgänge

1. Ausgangsversion der Datei merken.
2. Vor dem Speichern prüfen, ob die Datei extern verändert, gelöscht oder ersetzt wurde.
3. In eine temporäre Datei im selben Verzeichnis schreiben.
4. Bestehende Dateirechte berücksichtigen.
5. Schreibfehler und Fehler beim Schließen behandeln; geeignete Synchronisierung vorsehen.
6. Zieldatei durch Umbenennen ersetzen und temporäre Dateien bei Fehlern bereinigen.

Atomare Ersetzung allein verhindert keine gleichzeitigen Fremdänderungen. Dokumentiere verbleibende Grenzen der Konflikterkennung; verspreche keine exklusiven Dateisperren gegenüber anderen Programmen.

### Externe Änderungen

- Unveränderte geöffnete Dateien nach externer Änderung neu laden.
- Bei lokalen Änderungen einen Konflikt anzeigen und keine Version still verwerfen.
- Sichere Möglichkeiten anbieten: neu laden und lokale Änderungen nach Bestätigung verwerfen, lokale Fassung unter anderem Namen speichern oder abbrechen.
- Externe Löschung einer geöffneten Notiz gesondert behandeln.
- Watcher-Ereignisse bündeln und eigene Schreibvorgänge berücksichtigen, um Reload-Schleifen zu vermeiden.
- Atomare Speichervorgänge anderer Editoren berücksichtigen; geeignete Verzeichnisüberwachung verwenden.

## 9. Implementierungsetappen

### Etappe 1 – Fundament

- [x] Go-Toolchain prüfen und Mindestversion festlegen.
- [x] Kompatible Bubble-Tea-, Lip-Gloss- und Bubbles-Versionen einbinden.
- [x] Einstiegspunkt unter `cmd/termidian` anlegen und bisherigen Platzhalter ersetzen.
- [x] Minimales App-Modell mit Fenstergrößen und sauberem Beenden erstellen.
- [x] Responsives Layout, Fokus, Statuszeile und Hilfe implementieren.
- [x] Grundlegende Befehlspalette anlegen.
- [x] CI mit Formatprüfung, `go vet` und Tests auf Linux und macOS einrichten.
- [x] Start- und Entwicklungsbefehle in `README.md` dokumentieren.

Prüfstand: Go 1.27.4 ist laut offizieller Downloadliste stabil; auf Linux AMD64 temporär installiert. `gofmt`, `go vet`, `go test`, `go test -race` und Build erfolgreich. Interaktive Terminalprüfung und native macOS-Prüfung stehen noch aus; CI ist eingerichtet, aber hier nicht ausgeführt.

**Abnahme:** Die Anwendung startet, reagiert auf Größenänderungen, zeigt Hilfe und beendet sich mit wiederhergestelltem Terminalzustand. Noch nicht implementierte Aktionen werden nicht als funktionsfähig dargestellt.

### Etappe 2 – Lesbarer Vault

- [x] CLI-Pfad und Vault-Validierung implementieren.
- [x] Sichere Pfadbehandlung und Ignorierregeln implementieren.
- [x] Markdown-Dateien rekursiv laden und im Dateibaum darstellen.
- [x] Notizen asynchron öffnen und mit Glamour rendern.
- [x] Scrollbare Leseansicht implementieren.
- [x] Unscharfe Dateisuche ergänzen.
- [x] Leere Vaults, unlesbare Dateien und Ladefehler behandeln.
- [x] Test-Vault mit Unicode, verschachtelten Ordnern und Markdown-Beispielen anlegen.

Prüfstand: Formatprüfung, Vet, Tests, Race-Tests und Build unter Linux AMD64 erfolgreich; PTY-Smoke-Test bestätigt Start, Dateianzeige und Terminalwiederherstellung. CGO-freie Builds für alle vier Zielplattformen erfolgreich; macOS und ARM64 nicht nativ getestet. Konfigurationsdatei für zusätzliche Ignorierregeln folgt in Etappe 5; die Vault-API unterstützt bereits eine Ignorierliste.

**Abnahme:** Ein bestehender Vault kann geöffnet, durchsucht und gelesen werden, ohne Dateien zu verändern.

### Etappe 3 – Sicheres Bearbeiten

- [x] Eingebauten Editor integrieren.
- [x] Wechsel zwischen Lesen und Bearbeiten umsetzen.
- [x] Neue Notizen, Ordner und Dateiumbenennung implementieren.
- [x] Änderungsstatus und Dialoge für ungespeicherte Änderungen implementieren.
- [x] Atomare Speicherung und Konflikterkennung implementieren.
- [x] Fehlerfälle und temporäre Dateibereinigung testen.
- [x] Externen Editor anbinden.

Prüfstand: Formatprüfung, Vet, Unit-/Modelltests, Race-Tests und Build unter Linux AMD64 erfolgreich; Fehler bei Schreib-, Sync- und Schließvorgängen simuliert. PTY-Smoke-Test mit externem Editor, anschließendem Speichern und Terminalwiederherstellung erfolgreich. CGO-freie Builds aller vier Zielplattformen erfolgreich; macOS und ARM64 nicht nativ getestet. Der Editor verweigert Dateien, die Bubbles nicht verlustfrei darstellen kann. Bei Konflikten kann die lokale Fassung unter neuem Namen gespeichert werden. Die automatische Überwachung externer Änderungen folgt in Etappe 4. Die atomare Ersetzung ist keine exklusive Sperre; zwischen letzter Prüfung und Ersetzen können Fremdänderungen auftreten.

**Abnahme:** Notizen lassen sich erstellen, bearbeiten und sicher speichern. Erkannte externe Änderungen werden nicht still überschrieben. Fehlgeschlagene Speichervorgänge verlieren den lokalen Editorinhalt nicht.

### Etappe 4 – Vernetzte Notizen

- [x] Wiki-Link- und Tag-Erkennung implementieren.
- [x] Linkauflösung einschließlich mehrdeutiger und fehlender Ziele implementieren.
- [x] Links aus der Leseansicht öffnen können.
- [x] In-Memory-Index und Backlinks implementieren.
- [x] Volltextsuche mit Fundstellen und Tag-Filter ergänzen.
- [x] Dateisystem-Watcher mit gebündelten Ereignissen integrieren.
- [x] Index, Dateibaum und aktive Ansicht bei externen Änderungen aktualisieren.
- [x] Veraltete asynchrone Ergebnisse zuverlässig verwerfen.

Prüfstand: Parser-, Index-, Modell- und Watcher-Tests einschließlich atomarer Ersetzung, externer Änderung und Löschung auf Linux AMD64; Formatprüfung, Vet, Tests, Race-Tests und Builds geprüft. PTY-Smoke-Test für Linknavigation, Suche, externen Konflikt und Terminalwiederherstellung auf Linux AMD64. macOS und ARM64 wurden nur gebaut, nicht nativ ausgeführt. Pfadlose Ziele gleichen Dateinamen im gesamten Vault ab; pfadbasierte Ziele werden relativ zum Vault-Wurzelordner aufgelöst. Die Auflösung ist groß-/kleinschreibungssensitiv und liefert alle Treffer; Überschriftenlinks werden nicht aufgelöst.

**Abnahme:** Verknüpfte Notizen können navigiert werden. Backlinks und Suchergebnisse aktualisieren sich nach lokalen und externen Änderungen. Codebeispiele erzeugen keine falschen Wiki-Links.

### Etappe 5 – Release

- [x] TOML-Konfiguration und Themes abschließen.
- [x] Kleine Terminalfenster, lange Zeilen und Unicode-Darstellung prüfen.
- [x] Verhalten mit mehreren Tausend Notizen messen und Engpässe beheben.
- [ ] Native Tests unter Linux und macOS ausführen. (Linux AMD64 ausgeführt; macOS-CI eingerichtet, hier nicht ausgeführt.)
- [x] Release-Builds für alle vier Zielplattformen einrichten.
- [x] Archive und Prüfsummen mit GoReleaser erzeugen.
- [x] Installation, Bedienung und Kompatibilitätsgrenzen dokumentieren.
- [ ] MVP-Abnahmekriterien vollständig prüfen. (Native macOS-Laufzeittests und tatsächlicher Release stehen noch aus.)

Prüfstand: Linux AMD64: Formatierung, Vet, Tests, Race-Tests, PTY-Test mit externem Editor und Terminalwiederherstellung erfolgreich. GoReleaser 2.20.3 validiert; zwei lokale Snapshot-Builds erzeugten jeweils vier Archive mit identischen, erfolgreich verifizierten SHA-256-Prüfsummen. Kein Release veröffentlicht; die GitHub-Actions-Workflows wurden hier nicht ausgeführt. macOS und ARM64 wurden gebaut, aber nicht nativ ausgeführt.

Synthetische Messung auf Linux AMD64 (Ryzen 5 7500X3D, 5.000 kleine Notizen, warme Dateisystem-Caches): initiales Einlesen/Indexieren ca. 85 ms, Volltextsuche ca. 0,95 ms, Dateibaumansicht ca. 0,46 ms pro Aufruf. Die Backlink-Suche wurde von einem quadratischen Suchlauf (ein Durchlauf ca. 263 ms) auf einen linearen Durchlauf (ca. 0,47 ms) reduziert. Die Werte sind lokale Momentaufnahmen, keine Zusicherung für reale Vaults. Benchmarks liegen in `internal/index` und `internal/tui`.

**Abnahme:** Reproduzierbar konfigurierter Release-Prozess, erfolgreiche Builds für alle Zielplattformen und dokumentierter, getesteter Kernablauf.

## 10. Plattformen und Qualitätssicherung

### Build-Ziele

```text
linux/amd64
linux/arm64
darwin/amd64
darwin/arm64
```

Cross-Compilation ist kein Ersatz für Laufzeittests. Teste insbesondere Watcher, externen Editor und Terminalwiederherstellung nativ unter Linux und macOS. Dokumentiere, welche Architekturen nur gebaut und welche tatsächlich ausgeführt wurden.

### Testschwerpunkte

- [ ] Unit-Tests für Pfadvalidierung, Linkauflösung, Tags und Suche.
- [ ] Integrationstests mit temporären Vaults.
- [ ] Modelltests für Fokuswechsel, Dialoge und Nachrichtenverarbeitung.
- [ ] Layouttests bei verschiedenen Fenstergrößen.
- [ ] Unicode, Umlaute, Leerzeichen und lange Dateinamen.
- [ ] Unterschiede bei Groß-/Kleinschreibung auf Dateisystemen.
- [ ] Doppelte Notiznamen, defekte Links und fehlende Ziele.
- [ ] Externe Änderung, Löschung und atomare Dateiersetzung.
- [ ] Fehlende Berechtigungen und simulierte Schreibfehler.
- [ ] Pfad-Traversal und Symlinks.
- [ ] Kein stiller Datenverlust bei Dateiwechsel oder Beenden.
- [ ] Race-Checks für nebenläufige Komponenten, soweit von der Testplattform unterstützt.

### Standardprüfungen

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/termidian
```

`gofmt -l .` soll keine Dateien ausgeben. Für Race-Tests können abweichend vom normalen CGO-freien Build zusätzliche Toolchain-Voraussetzungen bestehen.

## 11. Arbeitsregeln für den Coding-Agenten

1. Vor Änderungen relevante Dateien und bestehende Konventionen lesen.
2. In kleinen, überprüfbaren Schritten arbeiten; keine späteren Großfunktionen vorziehen.
3. Den Kernablauf priorisieren: **Vault öffnen → Notiz auswählen → lesen → bearbeiten → sicher speichern**.
4. Fachlogik unabhängig von der TUI testen.
5. Keine destruktiven Änderungen an bestehenden Vaults durchführen.
6. Keine vollständige Obsidian-Kompatibilität behaupten.
7. Neue Abhängigkeiten nur mit konkretem Nutzen hinzufügen.
8. Nach jeder Etappe Tests und Build ausführen und Ergebnisse dokumentieren.
9. Nicht ausführbare Prüfungen als solche benennen, nicht als bestanden ausgeben.
10. README und diesen Plan bei relevanten Entscheidungen aktualisieren.
11. Am Ende eines Arbeitsschritts geänderte Dateien, Prüfungen und offene Punkte knapp zusammenfassen.

## 12. Definition of Done für den MVP

Der MVP ist abgeschlossen, wenn:

- Ein lokaler Markdown-Vault unter Linux und macOS geöffnet werden kann.
- Dateibaum, Leseansicht, einfacher Editor und Befehlspalette funktionieren.
- Notizen erstellt, umbenannt und sicher gespeichert werden können.
- Ungespeicherte Änderungen und externe Konflikte sichtbar behandelt werden.
- Wiki-Links, Backlinks, Dateisuche, Volltextsuche und einfache Tags funktionieren.
- Kleine Terminalfenster und Unicode-Inhalte sinnvoll behandelt werden.
- Kernfunktionen automatisiert getestet sind.
- Alle vier Build-Ziele erfolgreich erzeugt werden.
- Installation, Bedienung und bekannte Einschränkungen dokumentiert sind.

## 13. Erweiterungen nach dem MVP

Erst nach Abschluss des MVP priorisieren:

- Überschriftenlinks und weitere Linkvarianten
- Vorschau und kontrolliertes Aktualisieren eingehender Links beim Umbenennen
- Erweiterter Editor mit Undo/Redo und optionalen Vim-Tasten
- YAML-Frontmatter und strukturierte Metadaten
- Daily Notes und Vorlagen
- Persistenter Suchindex bei nachgewiesenem Bedarf
- Notiz- und Bild-Einbettungen mit terminalabhängiger Darstellung
- Alternative Graph- oder Beziehungsansichten
- Paketierung für Homebrew und ausgewählte Linux-Paketformate
