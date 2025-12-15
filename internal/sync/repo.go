package sync

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"orgmweb/internal/logger"
)

// RepoSync maneja la sincronización con el repositorio dotfiles
type RepoSync struct {
	repoDir         string
	applicationsDir string
	iconsDir        string
	webappsJSON     string
}

// NewRepoSync crea un nuevo RepoSync
func NewRepoSync(repoDir, applicationsDir, iconsDir, webappsJSON string) *RepoSync {
	return &RepoSync{
		repoDir:         repoDir,
		applicationsDir: applicationsDir,
		iconsDir:        iconsDir,
		webappsJSON:     webappsJSON,
	}
}

// Sync sincroniza el repositorio (clone o pull) y copia los archivos
// browserCmd es el comando del navegador a usar en los archivos .desktop
func (rs *RepoSync) Sync(browserCmd string) error {
	// Clonar o actualizar el repositorio
	if err := rs.ensureRepo(); err != nil {
		return fmt.Errorf("error sincronizando repositorio: %w", err)
	}
	
	// Copiar iconos primero (antes de los .desktop para validar referencias)
	logger.Debug("Copiando iconos desde el repositorio...")
	if err := rs.copyIcons(); err != nil {
		return fmt.Errorf("error copiando iconos: %w", err)
	}
	
	// Copiar archivos .desktop y actualizar con el navegador seleccionado
	logger.Debug("Copiando archivos .desktop desde el repositorio...")
	if err := rs.copyDesktopFiles(browserCmd); err != nil {
		return fmt.Errorf("error copiando archivos .desktop: %w", err)
	}
	
	// Copiar webapps.json si existe
	logger.Debug("Copiando webapps.json desde el repositorio...")
	if err := rs.copyWebappsJSON(); err != nil {
		return fmt.Errorf("error copiando webapps.json: %w", err)
	}
	
	return nil
}

// ensureRepo clona o actualiza el repositorio
func (rs *RepoSync) ensureRepo() error {
	repoURL := "https://github.com/osmargm1202/dotfiles.git"
	
	// Si el directorio existe, hacer pull
	if _, err := os.Stat(rs.repoDir); err == nil {
		// Verificar si es un repositorio git
		gitDir := filepath.Join(rs.repoDir, ".git")
		if _, err := os.Stat(gitDir); err == nil {
			// Hacer pull
			cmd := exec.Command("git", "-C", rs.repoDir, "pull")
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("error haciendo git pull: %w", err)
			}
			return nil
		}
	}
	
	// Crear directorio padre si no existe
	parentDir := filepath.Dir(rs.repoDir)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("error creando directorio: %w", err)
	}
	
	// Clonar repositorio
	cmd := exec.Command("git", "clone", repoURL, rs.repoDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error clonando repositorio: %w", err)
	}
	
	return nil
}

// copyDesktopFiles copia los archivos .desktop desde el repositorio,
// actualiza el comando Exec con el navegador seleccionado,
// y valida que los iconos referenciados existan localmente
func (rs *RepoSync) copyDesktopFiles(browserCmd string) error {
	repoDesktopDir := filepath.Join(rs.repoDir, "webapp", "desktop")
	
	// Verificar que el directorio existe
	if _, err := os.Stat(repoDesktopDir); os.IsNotExist(err) {
		logger.Debug("No se encontró directorio de .desktop en el repositorio: %s", repoDesktopDir)
		return nil // No hay archivos para copiar
	}
	
	// Leer archivos .desktop del repositorio
	entries, err := os.ReadDir(repoDesktopDir)
	if err != nil {
		return err
	}
	
	// Asegurar que el directorio de destino existe
	if err := os.MkdirAll(rs.applicationsDir, 0755); err != nil {
		return err
	}
	
	// Copiar cada archivo .desktop
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".desktop") {
			continue
		}
		
		src := filepath.Join(repoDesktopDir, entry.Name())
		dst := filepath.Join(rs.applicationsDir, entry.Name())
		
		data, err := os.ReadFile(src)
		if err != nil {
			logger.Debug("Error leyendo archivo .desktop %s: %v", src, err)
			continue // Continuar con el siguiente si hay error
		}
		
		// Extraer información del archivo .desktop
		desktopInfo := rs.parseDesktopFile(data)
		
		// Extraer el nombre del icono del archivo .desktop
		iconName := desktopInfo.icon
		if iconName != "" {
			// El valor en .desktop normalmente es el nombre lógico sin extensión.
			// Intentar primero como viene, y si no existe, probar con .png.
			iconPath := filepath.Join(rs.iconsDir, iconName)
			if _, err := os.Stat(iconPath); os.IsNotExist(err) {
				// Probar agregando .png
				iconPathPNG := filepath.Join(rs.iconsDir, iconName+".png")
				if _, errPNG := os.Stat(iconPathPNG); os.IsNotExist(errPNG) {
					logger.Debug("Icono referenciado no encontrado: %s ni %s (archivo .desktop: %s)", iconPath, iconPathPNG, entry.Name())
					// Continuar copiando el .desktop aunque el icono no exista
					// El usuario puede agregar el icono después
				} else {
					logger.Debug("Icono validado correctamente: %s", iconPathPNG)
				}
			} else {
				logger.Debug("Icono validado correctamente: %s", iconPath)
			}
		} else {
			logger.Debug("No se encontró referencia de icono en %s", entry.Name())
		}
		
		// Actualizar el comando Exec con el navegador seleccionado
		updatedData := rs.updateDesktopExec(data, browserCmd, desktopInfo.url, desktopInfo.appName)
		
		if err := os.WriteFile(dst, updatedData, 0755); err != nil {
			logger.Debug("Error escribiendo archivo .desktop %s: %v", dst, err)
			continue // Continuar con el siguiente si hay error
		}
		
		logger.Debug("Archivo .desktop copiado y actualizado: %s", entry.Name())
	}
	
	return nil
}

// desktopInfo contiene información extraída de un archivo .desktop
type desktopInfo struct {
	icon    string
	url     string
	appName string
}

// parseDesktopFile extrae información de un archivo .desktop
func (rs *RepoSync) parseDesktopFile(data []byte) desktopInfo {
	info := desktopInfo{}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		if strings.HasPrefix(line, "Icon=") {
			iconValue := strings.TrimPrefix(line, "Icon=")
			iconValue = strings.Trim(iconValue, "\"")
			if strings.Contains(iconValue, "/") {
				iconValue = filepath.Base(iconValue)
			}
			info.icon = iconValue
		} else if strings.HasPrefix(line, "Exec=") {
			execValue := strings.TrimPrefix(line, "Exec=")
			// Intentar extraer URL y nombre de la app del comando Exec
			// Formato esperado: browser --app="URL" --new-window --class="AppName"
			if strings.Contains(execValue, "--app=") {
				// Dividir por espacios pero respetando comillas
				parts := rs.splitExecCommand(execValue)
				for _, part := range parts {
					if strings.HasPrefix(part, "--app=") {
						url := strings.TrimPrefix(part, "--app=")
						url = strings.Trim(url, "\"")
						info.url = url
					}
					if strings.HasPrefix(part, "--class=") {
						appName := strings.TrimPrefix(part, "--class=")
						appName = strings.Trim(appName, "\"")
						info.appName = appName
					}
				}
			}
		} else if strings.HasPrefix(line, "Name=") && info.appName == "" {
			// Usar el campo Name como fallback para appName
			info.appName = strings.TrimPrefix(line, "Name=")
			info.appName = strings.Trim(info.appName, "\"")
		}
	}
	
	return info
}

// splitExecCommand divide un comando Exec respetando comillas
func (rs *RepoSync) splitExecCommand(cmd string) []string {
	var parts []string
	var current strings.Builder
	inQuotes := false
	quoteChar := byte(0)
	
	for i := 0; i < len(cmd); i++ {
		char := cmd[i]
		
		if (char == '"' || char == '\'') && (i == 0 || cmd[i-1] != '\\') {
			if !inQuotes {
				inQuotes = true
				quoteChar = char
			} else if char == quoteChar {
				inQuotes = false
				quoteChar = 0
			}
			current.WriteByte(char)
		} else if char == ' ' && !inQuotes {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		} else {
			current.WriteByte(char)
		}
	}
	
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	
	return parts
}

// updateDesktopExec actualiza el comando Exec en un archivo .desktop
func (rs *RepoSync) updateDesktopExec(data []byte, browserCmd, url, appName string) []byte {
	lines := strings.Split(string(data), "\n")
	var updatedLines []string
	
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "Exec=") {
			// Si no tenemos URL o appName, intentar extraerlos del comando original
			originalExec := strings.TrimPrefix(trimmedLine, "Exec=")
			if url == "" || appName == "" {
				info := rs.parseDesktopFile(data)
				if url == "" && info.url != "" {
					url = info.url
				}
				if appName == "" && info.appName != "" {
					appName = info.appName
				}
			}
			
			// Si aún no tenemos URL o appName, mantener el comando original pero actualizar el navegador
			if url == "" || appName == "" {
				// Intentar reemplazar solo el comando del navegador manteniendo los argumentos
				parts := rs.splitExecCommand(originalExec)
				if len(parts) > 0 {
					// Reemplazar el primer elemento (el navegador) con el nuevo
					parts[0] = browserCmd
					newExec := fmt.Sprintf("Exec=%s", strings.Join(parts, " "))
					updatedLines = append(updatedLines, newExec)
					logger.Debug("Actualizando Exec (manteniendo argumentos originales): %s", newExec)
				} else {
					updatedLines = append(updatedLines, line)
				}
			} else {
				// Construir nuevo comando Exec completo
				var newExec string
				if strings.HasPrefix(browserCmd, "flatpak run") {
					parts := strings.Fields(browserCmd)
					newExec = fmt.Sprintf("Exec=%s --app=\"%s\" --new-window --class=\"%s\"", 
						strings.Join(parts, " "), url, appName)
				} else {
					newExec = fmt.Sprintf("Exec=%s --app=\"%s\" --new-window --class=\"%s\"", 
						browserCmd, url, appName)
				}
				updatedLines = append(updatedLines, newExec)
				logger.Debug("Actualizando Exec: %s", newExec)
			}
		} else {
			updatedLines = append(updatedLines, line)
		}
	}
	
	return []byte(strings.Join(updatedLines, "\n"))
}


// copyIcons copia los iconos desde el repositorio
func (rs *RepoSync) copyIcons() error {
	repoIconsDir := filepath.Join(rs.repoDir, "webapp", "webapp-icons")
	
	// Verificar que el directorio existe
	if _, err := os.Stat(repoIconsDir); os.IsNotExist(err) {
		logger.Debug("No se encontró directorio de iconos en el repositorio: %s", repoIconsDir)
		return nil // No hay iconos para copiar
	}
	
	// Leer iconos del repositorio
	entries, err := os.ReadDir(repoIconsDir)
	if err != nil {
		return err
	}
	
	// Asegurar que el directorio de destino existe
	if err := os.MkdirAll(rs.iconsDir, 0755); err != nil {
		return err
	}
	
	copiedCount := 0
	// Copiar cada icono
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		// Solo copiar archivos PNG
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".png") {
			logger.Debug("Saltando archivo no PNG: %s", entry.Name())
			continue
		}
		
		src := filepath.Join(repoIconsDir, entry.Name())
		dst := filepath.Join(rs.iconsDir, entry.Name())
		
		data, err := os.ReadFile(src)
		if err != nil {
			logger.Debug("Error leyendo icono %s: %v", src, err)
			continue // Continuar con el siguiente si hay error
		}
		
		if err := os.WriteFile(dst, data, 0644); err != nil {
			logger.Debug("Error escribiendo icono %s: %v", dst, err)
			continue // Continuar con el siguiente si hay error
		}
		
		copiedCount++
		logger.Debug("Icono copiado: %s", entry.Name())
	}
	
	logger.Debug("Total de iconos copiados: %d", copiedCount)
	return nil
}

// copyWebappsJSON copia el webapps.json desde el repositorio
func (rs *RepoSync) copyWebappsJSON() error {
	repoJSONPath := filepath.Join(rs.repoDir, "webapp", "desktop", "webapps.json")
	
	// Verificar que el archivo existe
	if _, err := os.Stat(repoJSONPath); os.IsNotExist(err) {
		return nil // No hay JSON para copiar
	}
	
	// Leer y copiar el archivo
	data, err := os.ReadFile(repoJSONPath)
	if err != nil {
		return err
	}
	
	// Asegurar que el directorio de destino existe
	if err := os.MkdirAll(filepath.Dir(rs.webappsJSON), 0755); err != nil {
		return err
	}
	
	if err := os.WriteFile(rs.webappsJSON, data, 0644); err != nil {
		return err
	}
	
	return nil
}


