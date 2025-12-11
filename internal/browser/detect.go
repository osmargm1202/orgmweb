package browser

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// DetectBrowser detecta y retorna el comando de chromium disponible
// Prioriza: chromium nativo > org.chromium.chromium (flatpak)
func DetectBrowser() (string, error) {
	// Intentar chromium nativo primero
	if cmd, err := exec.LookPath("chromium"); err == nil {
		return cmd, nil
	}
	
	if cmd, err := exec.LookPath("chromium-browser"); err == nil {
		return cmd, nil
	}
	
	// Intentar flatpak
	flatpakCmd := "org.chromium.chromium"
	if isFlatpakInstalled(flatpakCmd) {
		return fmt.Sprintf("flatpak run %s", flatpakCmd), nil
	}
	
	return "", fmt.Errorf("no se encontró chromium instalado. Instala con: sudo pacman -S chromium o flatpak install org.chromium.chromium")
}

// isFlatpakInstalled verifica si un flatpak está instalado
func isFlatpakInstalled(appID string) bool {
	cmd := exec.Command("flatpak", "list", "--app", "--columns=application")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	
	return strings.Contains(string(output), appID)
}

// GetBrowserCommand retorna el comando completo para ejecutar chromium en modo app
func GetBrowserCommand(browser string, url string, appName string) []string {
	// Si es flatpak, ya viene con "flatpak run org.chromium.chromium"
	if strings.HasPrefix(browser, "flatpak run") {
		parts := strings.Fields(browser)
		return append(parts, fmt.Sprintf("--app=%s", url), "--new-window", fmt.Sprintf("--class=%s", appName))
	}
	
	// Chromium nativo
	return []string{
		browser,
		fmt.Sprintf("--app=%s", url),
		"--new-window",
		fmt.Sprintf("--class=%s", appName),
	}
}

// SanitizeAppName normaliza el nombre de la app para usarlo en archivos
func SanitizeAppName(name string) string {
	// Reemplazar espacios y caracteres especiales
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\\", "-")
	
	// Remover caracteres no válidos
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

// GetDesktopFileName retorna el nombre del archivo .desktop
func GetDesktopFileName(appName string) string {
	return filepath.Join(SanitizeAppName(appName) + ".desktop")
}


