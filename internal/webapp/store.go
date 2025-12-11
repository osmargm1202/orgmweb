package webapp

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Store maneja el almacenamiento de WebApps en JSON
type Store struct {
	path string
}

// NewStore crea un nuevo Store con la ruta al archivo JSON
func NewStore(jsonPath string) *Store {
	return &Store{path: jsonPath}
}

// Load carga todas las WebApps desde el archivo JSON
func (s *Store) Load() ([]*WebApp, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*WebApp{}, nil
		}
		return nil, fmt.Errorf("error leyendo webapps.json: %w", err)
	}
	
	var apps []*WebApp
	if len(data) == 0 || string(data) == "[]" {
		return apps, nil
	}
	
	if err := json.Unmarshal(data, &apps); err != nil {
		return nil, fmt.Errorf("error parseando JSON: %w", err)
	}
	
	return apps, nil
}

// Save guarda las WebApps en el archivo JSON
func (s *Store) Save(apps []*WebApp) error {
	data, err := json.MarshalIndent(apps, "", "  ")
	if err != nil {
		return fmt.Errorf("error serializando JSON: %w", err)
	}
	
	if err := os.WriteFile(s.path, data, 0644); err != nil {
		return fmt.Errorf("error escribiendo webapps.json: %w", err)
	}
	
	return nil
}

// Add añade o reemplaza una WebApp (por nombre, case-insensitive)
func (s *Store) Add(app *WebApp) error {
	apps, err := s.Load()
	if err != nil {
		return err
	}
	
	// Buscar si ya existe
	found := false
	for i, existing := range apps {
		if strings.EqualFold(existing.Name, app.Name) {
			apps[i] = app
			found = true
			break
		}
	}
	
	if !found {
		apps = append(apps, app)
	}
	
	return s.Save(apps)
}

// Remove elimina una WebApp por nombre
func (s *Store) Remove(name string) error {
	apps, err := s.Load()
	if err != nil {
		return err
	}
	
	var updated []*WebApp
	for _, app := range apps {
		if !strings.EqualFold(app.Name, name) {
			updated = append(updated, app)
		}
	}
	
	return s.Save(updated)
}

// Find busca una WebApp por nombre (case-insensitive)
func (s *Store) Find(name string) (*WebApp, error) {
	apps, err := s.Load()
	if err != nil {
		return nil, err
	}
	
	for _, app := range apps {
		if strings.EqualFold(app.Name, name) {
			return app, nil
		}
	}
	
	return nil, fmt.Errorf("webapp '%s' no encontrada", name)
}

// List retorna todas las WebApps
func (s *Store) List() ([]*WebApp, error) {
	return s.Load()
}


