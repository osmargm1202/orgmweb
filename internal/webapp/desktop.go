package webapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DesktopManager maneja la creación de archivos .desktop
type DesktopManager struct {
	applicationsDir string
}

// NewDesktopManager crea un nuevo DesktopManager
func NewDesktopManager(applicationsDir string) *DesktopManager {
	return &DesktopManager{applicationsDir: applicationsDir}
}

// CreateDesktopFile crea un archivo .desktop para la WebApp
func (dm *DesktopManager) CreateDesktopFile(app *WebApp, browserCmd string) error {
	sanitizedName := sanitizeAppName(app.Name)
	desktopPath := filepath.Join(dm.applicationsDir, sanitizedName+".desktop")
	
	// El icono debe ser solo el nombre del archivo (sin ruta completa)
	iconName := app.Icon
	if iconName == "" {
		iconName = sanitizedName + ".png"
	}
	
	// Construir comando Exec
	execCmd := buildExecCommand(browserCmd, app.URL, app.Name)
	
	content := fmt.Sprintf(`[Desktop Entry]
Version=1.0
Type=Application
Name=%s
Comment=%s
Exec=%s
Icon=%s
Categories=%s
NoDisplay=false
StartupWMClass=%s
StartupNotify=true
Terminal=false
`, app.Name, app.Description, execCmd, iconName, app.Categories, app.Name)
	
	if err := os.WriteFile(desktopPath, []byte(content), 0755); err != nil {
		return fmt.Errorf("error escribiendo .desktop: %w", err)
	}
	
	return nil
}

// RemoveDesktopFile elimina un archivo .desktop
func (dm *DesktopManager) RemoveDesktopFile(appName string) error {
	sanitizedName := sanitizeAppName(appName)
	desktopPath := filepath.Join(dm.applicationsDir, sanitizedName+".desktop")
	
	if err := os.Remove(desktopPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("error eliminando .desktop: %w", err)
	}
	
	return nil
}

// buildExecCommand construye el comando Exec para el .desktop
func buildExecCommand(browserCmd, url, appName string) string {
	// Si es flatpak, ya viene con "flatpak run org.chromium.chromium"
	if strings.HasPrefix(browserCmd, "flatpak run") {
		return fmt.Sprintf("%s --app=\"%s\" --new-window --class=\"%s\"", browserCmd, url, appName)
	}
	
	// Chromium nativo
	return fmt.Sprintf("%s --app=\"%s\" --new-window --class=\"%s\"", browserCmd, url, appName)
}

// sanitizeAppName normaliza el nombre de la app
func sanitizeAppName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\\", "-")
	
	var result strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			result.WriteRune(r)
		}
	}
	
	sanitized := result.String()
	if sanitized == "" {
		return "webapp"
	}
	
	return sanitized
}

