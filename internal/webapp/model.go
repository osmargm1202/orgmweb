package webapp

import "time"

// WebApp representa una aplicación web
type WebApp struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Categories  string `json:"categories"`
	Icon        string `json:"icon"` // Nombre del archivo del icono
	Created     string `json:"created"`
}

// NewWebApp crea una nueva WebApp con timestamp
func NewWebApp(name, url, description, categories, icon string) *WebApp {
	return &WebApp{
		Name:        name,
		URL:         url,
		Description: description,
		Categories:  categories,
		Icon:        icon,
		Created:     time.Now().UTC().Format(time.RFC3339),
	}
}


