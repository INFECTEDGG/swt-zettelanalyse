# Zettelanalyse

Zettelanalyse ist eine grafische Go-Anwendung, die Zettel über die
REST-Schnittstelle eines Zettelstores einliest. Sie zeigt die vorhandenen
Zettel und Tags, zählt die Häufigkeit der Tags und weist die Anzahl der im
aktuellen Monat veröffentlichten Zettel aus. Der Zugriff auf den Zettelstore
erfolgt ausschließlich lesend.

## [Projektauftrag](https://github.com/INFECTEDGG/swt-zettelanalyse/wiki/Projektauftrag-–-Zettelanalyse)

## Voraussetzungen

Diese Anleitung setzt voraus, dass

- das Repository bereits geklont oder als ZIP-Datei entpackt wurde,
- Go 1.27.4 installiert ist und
- Zettelstore 3.1.4 unter <http://localhost:23123/> läuft.

Es muss keine weitere Software separat installiert werden. Die benötigten
Go-Module werden beim Bauen automatisch geladen.

## Bauen

Im obersten Verzeichnis des Repositorys wird genau dieser Befehl ausgeführt:

```console
go build .
```

Dadurch entsteht unter Linux und macOS die ausführbare Datei
`Zettelanalyse`, unter Windows die Datei `Zettelanalyse.exe`.

## Bereitstellen und starten

Die erzeugte Programmdatei darf in ein beliebiges anderes Verzeichnis kopiert
und von dort gestartet werden. Weitere Dateien oder Verzeichnisse aus dem
Repository werden zur Laufzeit nicht benötigt.

Unter Linux und macOS:

```console
./Zettelanalyse
```

Unter Windows in PowerShell:

```powershell
.\Zettelanalyse.exe
```

Standardmäßig verbindet sich das Programm mit
`http://localhost:23123`. Eine andere Adresse kann beim Start übergeben werden,
zum Beispiel:

```console
./Zettelanalyse -adresse http://192.0.2.10:23123
```

Unter Windows wird im letzten Befehl `./Zettelanalyse` durch
`.\Zettelanalyse.exe` ersetzt.

## Bedienung

Nach dem Start öffnet sich das Programmfenster und lädt die Zettel automatisch.
Die obere Tabelle enthält ID, Titel und Tags der gelesenen Zettel. Die untere
Tabelle zeigt, in wie vielen Zetteln die einzelnen Tags vorkommen. In der
Statuszeile steht außerdem, wie viele Zettel insgesamt und im aktuellen Monat
geladen wurden.

Im Adressfeld kann die URL des Zettelstores geändert werden. Mit
**Aktualisieren** verbindet sich die Anwendung mit dieser Adresse und lädt die
Daten erneut. Das Schließen des Fensters beendet das Programm.

## Erwartete Daten im Zettelstore

Es sind keine speziell vorbereiteten Zettel erforderlich. Der Zettelstore muss
der Anwendung lediglich lesenden Zugriff auf seine Zettel-Metadaten erlauben.
Verwendet werden:

- die Zettel-ID,
- `title` für den angezeigten Titel,
- `tags` für die Tag-Auswertung und
- `published` für die Monatsauswertung.

Fehlt `title`, wird stattdessen die Zettel-ID angezeigt. Fehlt `published`,
wird für die Monatsauswertung die Zeitangabe aus einer 14-stelligen Zettel-ID
verwendet. Zettelstore-Systemzettel und das Handbuch werden nicht angezeigt.


## Unterschriften

**Projektteam:** Maximilian Stephan (223702), Bao Tram Ngo Thi (223165), Joshua Späth (222908), Bernadeta Mesulaj (218884), Dijar Temizkan (227604), Louis Sämann (223519), Leon Lawrence (207272), Naelo Mbonu (225007), Mantas Balciünas (226774).
