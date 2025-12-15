package webapp

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"orgmweb/internal/logger"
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
	logger.Debug("Intentando descargar icono para %s desde %s", appName, appURL)
	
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
	
	logger.Debug("Ruta de icono destino: %s", iconPath)
	
	// Intentar 1: favicon.ico directo
	faviconURL := baseURL + "/favicon.ico"
	logger.Debug("Intentando descargar desde: %s", faviconURL)
	if im.downloadWithWget(faviconURL, iconPath) {
		logger.Debug("Icono descargado exitosamente desde favicon.ico")
		return filepath.Base(iconPath), nil
	}
	
	// Intentar 2: Google Favicon API
	googleURL := fmt.Sprintf("https://www.google.com/s2/favicons?domain=%s&sz=128", parsedURL.Host)
	logger.Debug("Intentando descargar desde Google Favicon API: %s", googleURL)
	if im.downloadWithWget(googleURL, iconPath) {
		logger.Debug("Icono descargado exitosamente desde Google Favicon API")
		return filepath.Base(iconPath), nil
	}
	
	logger.Debug("No se pudo descargar el icono automáticamente desde ninguna fuente")
	return "", fmt.Errorf("no se pudo descargar el icono automáticamente")
}

// DownloadIconFromURL descarga un icono desde una URL proporcionada
func (im *IconManager) DownloadIconFromURL(iconURL, appName string) (string, error) {
	logger.Debug("Descargando icono desde URL: %s para %s", iconURL, appName)
	
	sanitizedName := sanitizeFileName(appName)
	iconPath := filepath.Join(im.iconsDir, sanitizedName+".png")
	
	logger.Debug("Ruta de icono destino: %s", iconPath)
	
	if !im.downloadWithWget(iconURL, iconPath) {
		logger.Debug("Error descargando icono desde %s", iconURL)
		return "", fmt.Errorf("no se pudo descargar el icono desde %s", iconURL)
	}
	
	logger.Debug("Icono descargado exitosamente desde URL")
	return filepath.Base(iconPath), nil
}

// CopyIconFromPath copia un icono desde una ruta local
func (im *IconManager) CopyIconFromPath(sourcePath, appName string) (string, error) {
	logger.Debug("Copiando icono desde ruta local: %s para %s", sourcePath, appName)
	
	sanitizedName := sanitizeFileName(appName)
	iconPath := filepath.Join(im.iconsDir, sanitizedName+".png")
	
	logger.Debug("Ruta de icono destino: %s", iconPath)
	
	// Leer archivo fuente
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		logger.Debug("Error leyendo icono desde %s: %v", sourcePath, err)
		return "", fmt.Errorf("error leyendo icono: %w", err)
	}
	
	logger.Debug("Icono leído correctamente, tamaño: %d bytes", len(data))
	
	// Escribir archivo destino
	if err := os.WriteFile(iconPath, data, 0644); err != nil {
		logger.Debug("Error escribiendo icono en %s: %v", iconPath, err)
		return "", fmt.Errorf("error escribiendo icono: %w", err)
	}
	
	logger.Debug("Icono copiado exitosamente")
	return filepath.Base(iconPath), nil
}

// downloadWithWget descarga un archivo usando wget
func (im *IconManager) downloadWithWget(url, target string) bool {
	// Verificar que wget existe
	if _, err := exec.LookPath("wget"); err != nil {
		logger.Debug("wget no encontrado en el sistema")
		return false
	}
	
	logger.Debug("Ejecutando wget para descargar: %s -> %s", url, target)
	cmd := exec.Command("wget", "-q", "-O", target, url)
	if err := cmd.Run(); err != nil {
		logger.Debug("Error ejecutando wget: %v", err)
		return false
	}
	
	// Verificar que el archivo se descargó correctamente
	info, err := os.Stat(target)
	if err != nil || info.Size() == 0 {
		logger.Debug("Archivo descargado inválido o vacío, eliminando: %s", target)
		os.Remove(target)
		return false
	}
	
	logger.Debug("Archivo descargado correctamente, tamaño: %d bytes", info.Size())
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


