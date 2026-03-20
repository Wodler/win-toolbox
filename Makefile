# Variablen
BINARY_NAME=WinConfigTool.exe
CONFIG_NAME=config.json
MANIFEST=app.manifest
SYSO=main.syso

.PHONY: all build deps config clean

all: deps build config

# Installiert notwendige Go-Tools und Abhängigkeiten
deps:
	@echo "Lade Go-Abhängigkeiten..."
	go mod tidy
	@echo "Installiere rsrc für Windows Manifeste..."
	go install github.com/akavel/rsrc@latest

# Erstellt die Windows-Executable
build:
	@echo "Generiere Windows-Ressourcen (Manifest)..."
	rsrc -manifest $(MANIFEST) -o $(SYSO)
	@echo "Kompiliere für Windows (amd64)..."
	# CGO_ENABLED=0 für statisches Linken ohne C-Abhängigkeiten (einfacher für Registry-Tools)
	# Hinweis: Fyne benötigt normalerweise CGO, für reine Windows-Cross-Compilation vom Mac aus 
	# ist 'fyne-cross' (Docker-basiert) die sicherste Methode.
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o $(BINARY_NAME) main.go
	@rm -f $(SYSO)
	@echo "Fertig! Datei: $(BINARY_NAME)"

# Erstellt eine beispielhafte config.json
config:
	@echo "Erstelle Standard-Konfiguration..."
	@echo '{ \
	  "hostname_key": "SYSTEM\\CurrentControlSet\\Control\\ComputerName\\ComputerName", \
	  "registry_tasks": [ \
	    { \
	      "name": "Credential Guard Deaktivieren", \
	      "path": "SYSTEM\\CurrentControlSet\\Control\\Lsa", \
	      "key": "LsaCfgFlags", \
	      "value": 0 \
	    }, \
	    { \
	      "name": "Windows Update Dienst deaktivieren", \
	      "path": "SYSTEM\\CurrentControlSet\\Services\\wuauserv", \
	      "key": "Start", \
	      "value": 4 \
	    } \
	  ] \
	}' > $(CONFIG_NAME)

# Aufräumen
clean:
	@echo "Aufräumen..."
	rm -f $(BINARY_NAME) $(SYSO)
