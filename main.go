package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/sys/windows/registry"
)

// Config Struktur für die JSON-Datei
type Config struct {
	HostnameKey   string         `json:"hostname_key"`
	RegistryTasks []RegistryTask `json:"registry_tasks"`
}

type RegistryTask struct {
	Name  string      `json:"name"`
	Path  string      `json:"path"`
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("WinConfigTool - Administrator")

	// Lade Konfiguration
	config, err := loadConfig("config.json")
	if err != nil {
		log.Printf("Fehler beim Laden der Konfiguration: %v", err)
	}

	// UI Elemente
	hostnameInput := widget.NewEntry()
	hostnameInput.SetPlaceHolder("Neuer Hostname...")

	credentialGuardCheck := widget.NewCheck("Windows Credential Guard deaktivieren", nil)

	applyBtn := widget.NewButton("Konfiguration anwenden", func() {
		// 1. Hostname ändern
		if hostnameInput.Text != "" {
			err := setHostname(hostnameInput.Text)
			if err != nil {
				dialog.ShowError(err, myWindow)
			} else {
				log.Printf("Hostname zu %s geändert (Neustart erforderlich)", hostnameInput.Text)
			}
		}

		// 2. Credential Guard (wenn Checkbox aktiv)
		if credentialGuardCheck.Checked {
			for _, task := range config.RegistryTasks {
				if task.Name == "Credential Guard Deaktivieren" {
					err := applyRegistryKey(task.Path, task.Key, task.Value)
					if err != nil {
						dialog.ShowError(fmt.Errorf("Fehler bei %s: %v", task.Name, err), myWindow)
					}
				}
			}
		}

		dialog.ShowInformation("Erfolg", "Änderungen wurden übernommen. Ein Neustart ist erforderlich.", myWindow)
	})

	content := container.NewVBox(
		widget.NewLabel("Systemkonfiguration"),
		widget.NewLabel("Hostname:"),
		hostnameInput,
		credentialGuardCheck,
		applyBtn,
	)

	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(400, 300))
	myWindow.ShowAndRun()
}

func loadConfig(path string) (Config, error) {
	var config Config
	file, err := os.Open(path)
	if err != nil {
		return config, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	return config, err
}

// applyRegistryKey setzt einen Registry-Key unter HKEY_LOCAL_MACHINE
func applyRegistryKey(path string, key string, value interface{}) error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ALL_ACCESS)
	if err != nil {
		// Falls der Pfad nicht existiert, versuchen zu erstellen
		k, _, err = registry.CreateKey(registry.LOCAL_MACHINE, path, registry.ALL_ACCESS)
		if err != nil {
			return err
		}
	}
	defer k.Close()

	switch v := value.(type) {
	case string:
		return k.SetStringValue(key, v)
	case float64: // JSON decodiert Zahlen standardmäßig als float64
		return k.SetDWordValue(key, uint32(v))
	case int:
		return k.SetDWordValue(key, uint32(v))
	case bool:
		val := uint32(0)
		if v {
			val = 1
		}
		return k.SetDWordValue(key, val)
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
}

// setHostname nutzt PowerShell für eine saubere Umbenennung
func setHostname(newName string) error {
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf("Rename-Computer -NewName '%s' -Force", newName))
	return cmd.Run()
}
