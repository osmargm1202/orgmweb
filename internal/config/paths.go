package config

import (
	"os"
	"path/filepath"
)

// Paths contiene las rutas del sistema para orgmweb
type Paths struct {
	ApplicationsDir string
	IconsDir        string
	WebappsJSON     string
	RepoDir         string
	LogsDir         string
}

// GetPaths retorna las rutas configuradas del sistema
func GetPaths() *Paths {
	homeDir, _ := os.UserHomeDir()
	
	return &Paths{
		ApplicationsDir: filepath.Join(homeDir, ".local", "share", "applications"),
		IconsDir:        filepath.Join(homeDir, ".local", "share", "icons"),
		WebappsJSON:     filepath.Join(homeDir, ".local", "share", "applications", "webapps.json"),
		RepoDir:         filepath.Join(homeDir, "Downloads", "dotfiles"),
		LogsDir:         filepath.Join(homeDir, ".local", "share", "orgmweb", "logs"),
	}
}

// EnsureDirs crea los directorios necesarios si no existen
func (p *Paths) EnsureDirs() error {
	dirs := []string{
		p.ApplicationsDir,
		p.IconsDir,
		p.LogsDir,
	}
	
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	
	// Crear webapps.json vacío si no existe
	if _, err := os.Stat(p.WebappsJSON); os.IsNotExist(err) {
		if err := os.WriteFile(p.WebappsJSON, []byte("[]"), 0644); err != nil {
			return err
		}
	}
	
	return nil
}


