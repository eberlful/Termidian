# Termidian: sechs Feature-Aufträge für den Coding-Agenten

Die Aufträge sind einzeln umsetzbar. Empfohlener Start: erst der Navigationsverlauf, dann die Shell-Inbox. Vor jeder Umsetzung `README.md`, `PLAN.md` und die betroffenen Tests lesen. Vorhandene Vault-, Such- und Speicherlogik wiederverwenden. Keine stillen Änderungen an Notizen, keine neuen Pflichtdateien im Vault. Neue TUI-Aktionen über die Befehlspalette zugänglich machen; Tastenkürzel erst nach Prüfung auf Konflikte ergänzen.

## 1. Navigationsverlauf mit Leseposition

**Ziel:** Nach einem Abstecher über Wiki-Links genau dort weiterlesen, wo man aufgehört hat.

- Für bewusst geöffnete Notizen Pfad und Leseposition in einem sitzungslokalen Verlauf halten. Bloßes Markieren im Dateibaum erzeugt keinen Eintrag.
- Aktionen „Zurück“ und „Vorwärts“ anbieten. Wer nach „Zurück“ eine neue Notiz öffnet, verwirft den bisherigen Vorwärtszweig. Die bestehende Abfrage für ungespeicherte Änderungen beibehalten.
- **Abnahme:** Von A (mehrere Seiten gescrollt) über B nach C wechseln. Zweimal „Zurück“ stellt A samt Position wieder her. Abbrechen eines Dateiwechsels verändert den Verlauf nicht. Ein inzwischen gelöschtes Ziel führt zu einer verständlichen Meldung statt zum Absturz.

## 2. Shell-Inbox mit `capture`

**Ziel:** Einen Gedanken oder eine Befehlsausgabe als Markdown-Notiz sichern, ohne die TUI zu starten.

- Vorgeschlagene Aufrufe: `termidian capture --vault ./wissen 'Checkliste ergänzen'` und `git diff --stat | termidian capture --vault ./wissen`. Ohne `--vault` das Arbeitsverzeichnis verwenden. Der bisherige TUI-Aufruf mit Vault-Pfad muss weiter funktionieren.
- Für die erste Version je Aufruf eine neue Datei unter `Inbox/` erzeugen; niemals an eine vorhandene Notiz anhängen oder sie ersetzen. Automatische Anlage von `Inbox/` als Teil dieses ausdrücklichen Schreibbefehls dokumentieren. Erfolg: relativen Dateipfad ausgeben. Fehler: Diagnose auf stderr und Exitcode ungleich null.
- **Abnahme:** Argument und mehrzeilige Pipe getrennt testen. Leere Eingabe und gleichzeitiges Angeben von Text und Pipe ohne Schreibzugriff ablehnen. Zwei gleichzeitige Captures behalten beide Inhalte. Ein Symlink namens `Inbox` darf keinen Schreibzugriff außerhalb des Vaults ermöglichen.

## 3. Vaultweite Aufgabenansicht

**Ziel:** Offene Markdown-Aufgaben finden, ohne eine zweite Aufgabenliste zu pflegen.

- „Offene Aufgaben“ zeigt gespeicherte `- [ ]`-Einträge mit Notizpfad, Zeilennummer und Text. Erledigte Einträge und Beispiele in Codeblöcken ignorieren. Ein Tagfilter schränkt die Ansicht auf Notizen mit dem betreffenden Tag ein.
- `Enter` öffnet die Fundstelle. In der ersten Version bleibt die Übersicht rein lesend; Abhaken erfolgt im normalen Editor.
- **Abnahme:** Zwei gleichlautende Aufgaben in unterschiedlichen Dateien führen jeweils zur richtigen Zeile. Nach Speichern einer erledigten Aufgabe erscheint sie beim erneuten Öffnen der Übersicht nicht mehr.

## 4. Lesender Link-Check

**Ziel:** Nach Umbenennungen prüfen können, welche Wiki-Links ins Leere oder zu mehreren möglichen Zielen führen.

- Bestehende Linkauflösung verwenden. Pro Fundstelle Quelle, Zeile, Linktext und Status („Ziel fehlt“ oder „mehrdeutig“) zeigen. `Enter` öffnet die Quelle, nicht das vermutete Ziel.
- Fehlende Links können absichtliche Platzhalter sein: als Hinweise behandeln. Keine Notizen anlegen und keine Links automatisch reparieren.
- **Abnahme:** Ein Test-Vault enthält einen eindeutigen Link, einen Platzhalter und einen mehrdeutigen Link. Nur die letzten beiden erscheinen; nach Prüfung und Navigation sind alle Dateien unverändert.

## 5. Überschriftensprung

- „Gliederung“ listet die Markdown-Überschriften der aktiven Notiz in Dokumentreihenfolge, nach Ebene eingerückt und per Texteingabe filterbar. Scheinüberschriften in Codeblöcken ignorieren.
- **Abnahme:** Zwei gleichnamige Abschnitte bleiben getrennt anwählbar. `Enter` springt zum gewählten Abschnitt; `Esc` lässt die ursprüngliche Leseposition unverändert.

## 6. Diff bei Speicherkonflikten

- „Änderungen vergleichen“ zeigt einen lesenden Zeilenvergleich zwischen der lokalen Editorfassung und dem aktuellen Stand auf der Platte. Beide Seiten klar beschriften; Unterschiede auch ohne Farben kenntlich machen. Kein automatischer Merge.
- **Abnahme:** Bei lokaler und externer Änderung sind hinzugefügte und entfernte Zeilen erkennbar. Öffnen und Schließen des Vergleichs verändert weder Editorpuffer noch Datei. Bei extern gelöschter Datei den Zustand ausdrücklich anzeigen. Die bestehende Versionsprüfung beim Speichern bleibt aktiv.

## Fertig pro Änderung

Passende Modell-, Parser- oder CLI-Tests für die genannten Fälle hinzufügen, Bedienung und Grenzen in `README.md` dokumentieren, geänderten Go-Code formatieren und `go test ./...` ausführen. Nicht ausgeführte Prüfungen im Abschlussbericht nennen.
