package webapp

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// IconManager maneja la descarga y gestión de iconos
type IconManager struct {
	iconsDir string
}

// NewIconManager crea un nuevo IconManager
func NewIconManager(iconsDir string) *IconManager {
	return &IconManager{iconsDir: iconsDir}
}

// DownloadIcon intenta descargar el icono automáticamente
// Retorna el nombre del archivo del icono o error
func (im *IconManager) DownloadIcon(appURL, appName string) (string, error) {
	parsedURL, err := url.Parse(appURL)
	if err != nil {
		return "", fmt.Errorf("URL inválida: %w", err)
	}
	
	// Si no tiene scheme, asumir https
	if parsedURL.Scheme == "" {
		parsedURL.Scheme = "https"
		appURL = parsedURL.String()
	}
	
	baseURL := fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)
	sanitizedName := sanitizeFileName(appName)
	iconPath := filepath.Join(im.iconsDir, sanitizedName+".png")
	
	// Intentar 1: favicon.ico directo
	faviconURL := baseURL + "/favicon.ico"
	if im.downloadWithWget(faviconURL, iconPath) {
		return filepath.Base(iconPath), nil
	}
	
	// Intentar 2: Google Favicon API
	googleURL := fmt.Sprintf("https://www.google.com/s2/favicons?domain=%s&sz=128", parsedURL.Host)
	if im.downloadWithWget(googleURL, iconPath) {
		return filepath.Base(iconPath), nil
	}
	
	return "", fmt.Errorf("no se pudo descargar el icono automáticamente")
}

// DownloadIconFromURL descarga un icono desde una URL proporcionada
func (im *IconManager) DownloadIconFromURL(iconURL, appName string) (string, error) {
	sanitizedName := sanitizeFileName(appName)
	iconPath := filepath.Join(im.iconsDir, sanitizedName+".png")
	
	if !im.downloadWithWget(iconURL, iconPath) {
		return "", fmt.Errorf("no se pudo descargar el icono desde %s", iconURL)
	}
	
	return filepath.Base(iconPath), nil
}

// CopyIconFromPath copia un icono desde una ruta local
func (im *IconManager) CopyIconFromPath(sourcePath, appName string) (string, error) {
	sanitizedName := sanitizeFileName(appName)
	iconPath := filepath.Join(im.iconsDir, sanitizedName+".png")
	
	// Leer archivo fuente
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return "", fmt.Errorf("error leyendo icono: %w", err)
	}
	
	// Escribir archivo destino
	if err := os.WriteFile(iconPath, data, 0644); err != nil {
		return "", fmt.Errorf("error escribiendo icono: %w", err)
	}
	
	return filepath.Base(iconPath), nil
}

// downloadWithWget descarga un archivo usando wget
func (im *IconManager) downloadWithWget(url, target string) bool {
	// Verificar que wget existe
	if _, err := exec.LookPath("wget"); err != nil {
		return false
	}
	
	cmd := exec.Command("wget", "-q", "-O", target, url)
	if err := cmd.Run(); err != nil {
		return false
	}
	
	// Verificar que el archivo se descargó correctamente
	info, err := os.Stat(target)
	if err != nil || info.Size() == 0 {
		os.Remove(target)
		return false
	}
	
	return true
}

// sanitizeFileName normaliza un nombre para usarlo como nombre de archivo
func sanitizeFileName(name string) string {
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


