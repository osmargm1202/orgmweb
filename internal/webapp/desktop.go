package webapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"orgmweb/internal/logger"
)

// DesktopManager maneja la creación de archivos .desktop
type DesktopManager struct {
	applicationsDir string
	iconsDir        string
}

// NewDesktopManager crea un nuevo DesktopManager
func NewDesktopManager(applicationsDir string) *DesktopManager {
	return &DesktopManager{applicationsDir: applicationsDir}
}

// NewDesktopManagerWithIcons crea un nuevo DesktopManager con directorio de iconos
func NewDesktopManagerWithIcons(applicationsDir, iconsDir string) *DesktopManager {
	return &DesktopManager{
		applicationsDir: applicationsDir,
		iconsDir:        iconsDir,
	}
}

// CreateDesktopFile crea un archivo .desktop para la WebApp
func (dm *DesktopManager) CreateDesktopFile(app *WebApp, browserCmd string) error {
	sanitizedName := sanitizeAppName(app.Name)
	desktopPath := filepath.Join(dm.applicationsDir, sanitizedName+".desktop")
	
	logger.Debug("Creando archivo .desktop: %s", desktopPath)
	
	// El valor en el .desktop debe ser SOLO el nombre lógico del icono (sin ruta ni extensión)
	iconKey := app.Icon
	if iconKey == "" {
		// Si no se especificó, usar el nombre sanitizado de la app
		iconKey = sanitizedName
		logger.Debug("Icono no especificado, usando nombre lógico por defecto: %s", iconKey)
	} else {
		// Si viene con ruta o extensión (ej: /ruta/Gmail.png), quedarnos solo con el nombre sin extensión (Gmail)
		base := filepath.Base(iconKey)
		ext := filepath.Ext(base)
		if ext != "" {
			iconKey = strings.TrimSuffix(base, ext)
		} else {
			iconKey = base
		}
		logger.Debug("Icono recibido '%s', nombre lógico usado en .desktop: '%s'", app.Icon, iconKey)
	}

	// Validar que el archivo físico del icono exista si tenemos el directorio de iconos configurado
	// Asumimos que el archivo real es PNG: <iconKey>.png
	if dm.iconsDir != "" {
		iconFileName := iconKey + ".png"
		iconPath := filepath.Join(dm.iconsDir, iconFileName)
		if _, err := os.Stat(iconPath); os.IsNotExist(err) {
			logger.Debug("Advertencia: Icono no encontrado en %s, el archivo .desktop se creará pero el icono puede no mostrarse", iconPath)
		} else {
			logger.Debug("Icono validado correctamente: %s", iconPath)
		}
	} else {
		logger.Debug("Directorio de iconos no configurado, saltando validación de icono")
	}
	
	// Construir comando Exec
	execCmd := buildExecCommand(browserCmd, app.URL, app.Name)
	logger.Debug("Comando Exec: %s", execCmd)
	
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
`, app.Name, app.Description, execCmd, iconKey, app.Categories, app.Name)
	
	if err := os.WriteFile(desktopPath, []byte(content), 0755); err != nil {
		return fmt.Errorf("error escribiendo .desktop: %w", err)
	}
	
	logger.Debug("Archivo .desktop creado exitosamente: %s", desktopPath)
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
	// Si es flatpak, ya viene con "flatpak run org.chromium.Chromium"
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

