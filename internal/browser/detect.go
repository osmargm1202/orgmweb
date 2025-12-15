package browser

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
)

// DetectBrowser detecta y retorna el comando de chromium disponible
// Prioriza: chromium nativo > org.chromium.Chromium (flatpak)
func DetectBrowser() (string, error) {
	// Intentar chromium nativo primero
	if cmd, err := exec.LookPath("chromium"); err == nil {
		return cmd, nil
	}
	
	if cmd, err := exec.LookPath("chromium-browser"); err == nil {
		return cmd, nil
	}
	
	// Intentar flatpak
	flatpakCmd := "org.chromium.Chromium"
	if isFlatpakInstalled(flatpakCmd) {
		return fmt.Sprintf("flatpak run %s", flatpakCmd), nil
	}
	
	return "", fmt.Errorf("no se encontró chromium instalado. Instala con: sudo pacman -S chromium o flatpak install org.chromium.Chromium")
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
	// Si es flatpak, ya viene con "flatpak run org.chromium.Chromium"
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

// SelectBrowser permite al usuario seleccionar qué Chromium usar
// Retorna el comando del navegador seleccionado o error
func SelectBrowser() (string, error) {
	var systemBrowser string
	var flatpakAvailable bool

	// Verificar Chromium del sistema
	if cmd, err := exec.LookPath("chromium"); err == nil {
		systemBrowser = cmd
	} else if cmd, err := exec.LookPath("chromium-browser"); err == nil {
		systemBrowser = cmd
	}

	// Verificar Flatpak
	flatpakAvailable = isFlatpakInstalled("org.chromium.Chromium")

	// Si solo hay una opción disponible, retornarla directamente
	if systemBrowser != "" && !flatpakAvailable {
		return systemBrowser, nil
	}
	if systemBrowser == "" && flatpakAvailable {
		return "flatpak run org.chromium.Chromium", nil
	}

	// Si no hay ninguna opción, retornar error
	if systemBrowser == "" && !flatpakAvailable {
		return "", fmt.Errorf("no se encontró chromium instalado. Instala con: sudo pacman -S chromium o flatpak install org.chromium.Chromium")
	}

	// Si ambas están disponibles, mostrar menú de selección
	var selected string
	var options []huh.Option[string]

	if systemBrowser != "" {
		options = append(options, huh.NewOption("Chromium del sistema", "system"))
	}
	if flatpakAvailable {
		options = append(options, huh.NewOption("Chromium Flatpak (org.chromium.Chromium)", "flatpak"))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Selecciona qué Chromium utilizar").
				Options(options...).
				Value(&selected),
		),
	)

	if err := form.Run(); err != nil {
		return "", fmt.Errorf("error seleccionando navegador: %w", err)
	}

	if selected == "system" {
		return systemBrowser, nil
	} else if selected == "flatpak" {
		return "flatpak run org.chromium.Chromium", nil
	}

	return "", fmt.Errorf("selección inválida")
}


