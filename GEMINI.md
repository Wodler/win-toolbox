# Windows System Customizer (WSC)

## Ziel
Ein Go-basiertes Windows-Tool mit GUI zur Automatisierung von Systemkonfigurationen.

## Kernfunktionen
- **Hostname:** Ändern des Rechnernamens über die UI.
- **Network:** Ändern der IP Addresse und des Gateways über die UI.
- **Registry Tweaks:** Setzen vordefinierter Keys (Credential Guard aus, etc.).
- **Windows Updates:** Deaktivieren der Dienste nach initialem Run.
- **Remote Tools:** Konfiguration von VNC & TeamViewer Passwörtern (Registry-basiert).

## Technische Details
- **Sprache:** Go (1.23+)
- **UI-Framework:** Fyne (fyne.io)
- **Privilegien:** Erfordert `requireAdministrator` im Windows-Manifest.
- **Modus:** 100% Offline-fähig.

## Konfigurations-Struktur (Beispiel)
{
  "registry_tasks": [
    { "path": "HKLM\\SYSTEM\\...", "key": "LsaCfgFlags", "value": 0 }
  ],
  "hostname": "IT-WORKSTATION-01"
}
