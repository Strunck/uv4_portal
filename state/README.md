# package state 

### ui = fn(state)

Jeder User bekommt seinen eigenen Server State. In diesem Objekt, werden alle Variablen und nützlichen Dinge abgebildet, die den User interessieren.
Der State wird über Pup/Sub Mechanismus (NATS) aktualisiert.

Es muss also folgende Methoden geben:
- Verbindung mit der Anlage herstellen
- Prüfen, ob die Anlage Online ist
- Auf Aktualisierung von Variablen reagieren
