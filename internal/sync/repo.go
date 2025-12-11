package sync

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
func (rs *RepoSync) Sync() error {
	// Clonar o actualizar el repositorio
	if err := rs.ensureRepo(); err != nil {
		return fmt.Errorf("error sincronizando repositorio: %w", err)
	}
	
	// Copiar archivos .desktop
	if err := rs.copyDesktopFiles(); err != nil {
		return fmt.Errorf("error copiando archivos .desktop: %w", err)
	}
	
	// Copiar iconos
	if err := rs.copyIcons(); err != nil {
		return fmt.Errorf("error copiando iconos: %w", err)
	}
	
	// Copiar webapps.json si existe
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

// copyDesktopFiles copia los archivos .desktop desde el repositorio
func (rs *RepoSync) copyDesktopFiles() error {
	repoDesktopDir := filepath.Join(rs.repoDir, "webapp", "desktop")
	
	// Verificar que el directorio existe
	if _, err := os.Stat(repoDesktopDir); os.IsNotExist(err) {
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
			continue // Continuar con el siguiente si hay error
		}
		
		if err := os.WriteFile(dst, data, 0755); err != nil {
			continue // Continuar con el siguiente si hay error
		}
	}
	
	return nil
}

// copyIcons copia los iconos desde el repositorio
func (rs *RepoSync) copyIcons() error {
	repoIconsDir := filepath.Join(rs.repoDir, "webapp", "webapp-icons")
	
	// Verificar que el directorio existe
	if _, err := os.Stat(repoIconsDir); os.IsNotExist(err) {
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
	
	// Copiar cada icono
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		// Solo copiar archivos PNG
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".png") {
			continue
		}
		
		src := filepath.Join(repoIconsDir, entry.Name())
		dst := filepath.Join(rs.iconsDir, entry.Name())
		
		data, err := os.ReadFile(src)
		if err != nil {
			continue // Continuar con el siguiente si hay error
		}
		
		if err := os.WriteFile(dst, data, 0644); err != nil {
			continue // Continuar con el siguiente si hay error
		}
	}
	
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


