package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"orgmweb/internal/browser"
	"orgmweb/internal/config"
	"orgmweb/internal/logger"
	"orgmweb/internal/sync"
	"orgmweb/internal/webapp"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var (
	menuCmd = &cobra.Command{
		Use:   "menu",
		Short: "Menú interactivo principal",
		Run:   runMenu,
	}

	listCmd = &cobra.Command{
		Use:   "list",
		Short: "Listar todas las WebApps",
		Run:   runList,
	}

	newCmd = &cobra.Command{	
		Use:   "new",
		Short: "Crear una nueva WebApp",
		Run:   runNew,
	}

	editCmd = &cobra.Command{
		Use:   "edit [nombre]",
		Short: "Editar una WebApp existente",
		Args:  cobra.MaximumNArgs(1),
		Run:   runEdit,
	}

	deleteCmd = &cobra.Command{
		Use:   "delete [nombre]",
		Short: "Eliminar una WebApp",
		Args:  cobra.MaximumNArgs(1),
		Run:   runDelete,
	}

	launchCmd = &cobra.Command{
		Use:   "launch [nombre]",
		Short: "Lanzar una WebApp",
		Args:  cobra.MinimumNArgs(1),
		Run:   runLaunch,
	}

	syncCmd = &cobra.Command{
		Use:   "sync",
		Short: "Sincronizar con el repositorio dotfiles",
		Run:   runSync,
	}
)

func init() {
	rootCmd.AddCommand(menuCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(editCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(launchCmd)
	rootCmd.AddCommand(syncCmd)
}

func runMenu(cmd *cobra.Command, args []string) {
	paths := config.GetPaths()
	if err := paths.EnsureDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	for {
		var action string
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("orgmweb - Gestor de WebApps").
					Options(
						huh.NewOption("Crear nueva WebApp", "new"),
						huh.NewOption("Listar y lanzar WebApps", "list"),
						huh.NewOption("Editar WebApp", "edit"),
						huh.NewOption("Eliminar WebApp", "delete"),
						huh.NewOption("Sincronizar con repositorio", "sync"),
						huh.NewOption("Salir", "exit"),
					).
					Value(&action),
			),
		)

		if err := form.Run(); err != nil || action == "exit" {
			return
		}

		switch action {
		case "new":
			createWebApp()
		case "list":
			listAndLaunch()
		case "edit":
			editWebApp("")
		case "delete":
			deleteWebApp("")
		case "sync":
			syncRepo()
		}
	}
}

func runList(cmd *cobra.Command, args []string) {
	listAndLaunch()
}

func runNew(cmd *cobra.Command, args []string) {
	createWebApp()
}

func runEdit(cmd *cobra.Command, args []string) {
	name := ""
	if len(args) > 0 {
		name = strings.Join(args, " ")
	}
	editWebApp(name)
}

func runDelete(cmd *cobra.Command, args []string) {
	name := ""
	if len(args) > 0 {
		name = strings.Join(args, " ")
	}
	deleteWebApp(name)
}

func runLaunch(cmd *cobra.Command, args []string) {
	name := strings.Join(args, " ")
	launchWebApp(name)
}

func runSync(cmd *cobra.Command, args []string) {
	syncRepo()
}

// createWebApp crea una nueva WebApp
func createWebApp() {
	paths := config.GetPaths()
	if err := paths.EnsureDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	// Seleccionar navegador
	browserCmd, err := browser.SelectBrowser()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	logger.Debug("Navegador seleccionado: %s", browserCmd)

	var name, urlInput, description, categories string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Nombre de la WebApp").
				Placeholder("Ej: Gmail").
				Value(&name),
			huh.NewInput().
				Title("URL").
				Placeholder("https://ejemplo.com o localhost:8080").
				Value(&urlInput),
			huh.NewInput().
				Title("Descripción").
				Placeholder("Descripción de la aplicación").
				Value(&description),
		),
	)

	if err := form.Run(); err != nil {
		return
	}

	if strings.TrimSpace(name) == "" || strings.TrimSpace(urlInput) == "" {
		fmt.Fprintf(os.Stderr, "Error: nombre y URL son requeridos\n")
		return
	}

	// Normalizar URL
	finalURL := normalizeURL(urlInput)
	logger.Debug("URL normalizada: %s", finalURL)

	// Seleccionar categoría
	categories = selectCategory()
	if categories == "" {
		return
	}

	// Descargar icono
	iconManager := webapp.NewIconManager(paths.IconsDir)
	iconName, err := iconManager.DownloadIcon(finalURL, name)
	if err != nil {
		logger.Debug("No se pudo descargar icono automáticamente: %v", err)

		// Pedir icono manualmente
		iconSource := selectIconSource()
		if iconSource == "" {
			return
		}

		if strings.HasPrefix(iconSource, "http://") || strings.HasPrefix(iconSource, "https://") {
			iconName, err = iconManager.DownloadIconFromURL(iconSource, name)
		} else {
			iconName, err = iconManager.CopyIconFromPath(iconSource, name)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error con el icono: %v\n", err)
			return
		}
	}

	// Crear WebApp
	if description == "" {
		description = fmt.Sprintf("%s WebApp", name)
	}

	app := webapp.NewWebApp(name, finalURL, description, categories, iconName)

	// Crear archivo .desktop
	desktopManager := webapp.NewDesktopManagerWithIcons(paths.ApplicationsDir, paths.IconsDir)
	if err := desktopManager.CreateDesktopFile(app, browserCmd); err != nil {
		fmt.Fprintf(os.Stderr, "Error creando .desktop: %v\n", err)
		return
	}

	// Guardar en JSON
	store := webapp.NewStore(paths.WebappsJSON)
	if err := store.Add(app); err != nil {
		fmt.Fprintf(os.Stderr, "Error guardando WebApp: %v\n", err)
		return
	}

	fmt.Printf("✓ WebApp '%s' creada correctamente\n", name)
}

// normalizeURL normaliza la URL proporcionada
func normalizeURL(urlInput string) string {
	urlInput = strings.TrimSpace(urlInput)

	// Si ya tiene http:// o https://, retornar tal cual
	if strings.HasPrefix(urlInput, "http://") || strings.HasPrefix(urlInput, "https://") {
		return urlInput
	}

	// Si es localhost o IP, preguntar por el protocolo
	if strings.HasPrefix(urlInput, "localhost") || strings.HasPrefix(urlInput, "127.0.0.1") ||
		strings.HasPrefix(urlInput, "192.168.") || strings.HasPrefix(urlInput, "10.0.") {
		var protocol string
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Selecciona el protocolo").
					Options(
						huh.NewOption("http://", "http://"),
						huh.NewOption("https://", "https://"),
						huh.NewOption("Sin protocolo (aplicación local)", ""),
					).
					Value(&protocol),
			),
		)

		if err := form.Run(); err != nil {
			return urlInput
		}

		return protocol + urlInput
	}

	// Por defecto, usar https://
	return "https://" + urlInput
}

// selectCategory permite seleccionar la categoría de la aplicación
func selectCategory() string {
	var category string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Categoría de la aplicación").
				Options(
					huh.NewOption("AudioVideo (Media)", "AudioVideo;"),
					huh.NewOption("Development (Herramientas)", "Development;"),
					huh.NewOption("Education", "Education;"),
					huh.NewOption("Game", "Game;"),
					huh.NewOption("Graphics", "Graphics;"),
					huh.NewOption("Network / Web", "Network;WebBrowser;"),
					huh.NewOption("Office / Productividad", "Office;"),
					huh.NewOption("Science", "Science;"),
					huh.NewOption("System", "System;"),
					huh.NewOption("Utility", "Utility;"),
					huh.NewOption("Personalizado", "custom"),
				).
				Value(&category),
		),
	)

	if err := form.Run(); err != nil || category == "" {
		return ""
	}

	if category == "custom" {
		var custom string
		customForm := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Categorías personalizadas (separadas por ;)").
					Placeholder("Network;WebBrowser;").
					Value(&custom),
			),
		)
		if err := customForm.Run(); err != nil || strings.TrimSpace(custom) == "" {
			return ""
		}
		return custom
	}

	return category
}

// selectIconSource permite seleccionar el origen del icono
func selectIconSource() string {
	var source string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Origen del icono").
				Options(
					huh.NewOption("URL del icono", "url"),
					huh.NewOption("Ruta local del archivo", "file"),
				).
				Value(&source),
		),
	)

	if err := form.Run(); err != nil || source == "" {
		return ""
	}

	if source == "url" {
		var iconURL string
		urlForm := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("URL del icono").
					Placeholder("https://ejemplo.com/icono.png").
					Value(&iconURL),
			),
		)
		if err := urlForm.Run(); err != nil || strings.TrimSpace(iconURL) == "" {
			return ""
		}
		return iconURL
	} else {
		var iconPath string
		pathForm := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Ruta del icono").
					Placeholder("/ruta/a/icono.png").
					Value(&iconPath),
			),
		)
		if err := pathForm.Run(); err != nil || strings.TrimSpace(iconPath) == "" {
			return ""
		}
		return iconPath
	}
}

// promptIconURL pide una URL de icono
func promptIconURL() string {
	var iconURL string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("URL del icono").
				Placeholder("https://ejemplo.com/icono.png").
				Value(&iconURL),
		),
	)
	if err := form.Run(); err != nil || strings.TrimSpace(iconURL) == "" {
		return ""
	}
	return iconURL
}

// promptIconPath pide una ruta local de icono
func promptIconPath() string {
	var iconPath string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Ruta del icono (.png)").
				Placeholder("/ruta/a/icono.png").
				Value(&iconPath),
		),
	)
	if err := form.Run(); err != nil || strings.TrimSpace(iconPath) == "" {
		return ""
	}
	return iconPath
}

// listAndLaunch lista las WebApps y permite lanzar una
func listAndLaunch() {
	paths := config.GetPaths()
	store := webapp.NewStore(paths.WebappsJSON)

	apps, err := store.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	if len(apps) == 0 {
		fmt.Println("No hay WebApps registradas")
		return
	}

	options := make([]huh.Option[string], 0, len(apps))
	for _, app := range apps {
		label := fmt.Sprintf("%s (%s)", app.Name, app.URL)
		options = append(options, huh.NewOption(label, app.Name))
	}

	var selected string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Selecciona una WebApp para lanzar").
				Options(options...).
				Value(&selected),
		),
	)

	if err := form.Run(); err != nil || selected == "" {
		return
	}

	launchWebApp(selected)
}

// launchWebApp lanza una WebApp por nombre
func launchWebApp(name string) {
	paths := config.GetPaths()
	store := webapp.NewStore(paths.WebappsJSON)

	app, err := store.Find(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	browserCmd, err := browser.SelectBrowser()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	cmdParts := browser.GetBrowserCommand(browserCmd, app.URL, app.Name)
	cmd := exec.Command(cmdParts[0], cmdParts[1:]...)

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error lanzando %s: %v\n", app.Name, err)
		return
	}

	fmt.Printf("✓ Lanzando %s...\n", app.Name)
	logger.Debug("Comando ejecutado: %v", cmdParts)
}

// editWebApp edita una WebApp existente
func editWebApp(name string) {
	paths := config.GetPaths()
	store := webapp.NewStore(paths.WebappsJSON)

	// Si no se proporcionó nombre, listar para seleccionar
	if name == "" {
		apps, err := store.List()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(apps) == 0 {
			fmt.Println("No hay WebApps registradas")
			return
		}

		options := make([]huh.Option[string], 0, len(apps))
		for _, app := range apps {
			options = append(options, huh.NewOption(app.Name, app.Name))
		}

		var selected string
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Selecciona la WebApp a editar").
					Options(options...).
					Value(&selected),
			),
		)

		if err := form.Run(); err != nil || selected == "" {
			return
		}

		name = selected
	}

	app, err := store.Find(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	// Formulario de edición
	var urlInput, description, categories string
	urlInput = app.URL
	description = app.Description
	categories = app.Categories

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("URL").
				Value(&urlInput),
			huh.NewInput().
				Title("Descripción").
				Value(&description),
			huh.NewInput().
				Title("Categorías").
				Value(&categories),
		),
	)

	if err := form.Run(); err != nil {
		return
	}

	// Actualizar app
	finalURL := normalizeURL(urlInput)
	app.URL = finalURL
	app.Description = description
	app.Categories = categories

	// Preguntar si se desea cambiar el icono
	var changeIcon bool
	changeIconForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("¿Cambiar el icono?").
				Affirmative("Sí").
				Negative("No").
				Value(&changeIcon),
		),
	)
	if err := changeIconForm.Run(); err != nil {
		return
	}

	if changeIcon {
		iconManager := webapp.NewIconManager(paths.IconsDir)

		var iconOption string
		iconOptionForm := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Selecciona origen del icono").
					Options(
						huh.NewOption("Descargar automáticamente (favicon)", "auto"),
						huh.NewOption("URL del icono", "url"),
						huh.NewOption("Ruta local del archivo", "file"),
					).
					Value(&iconOption),
			),
		)
		if err := iconOptionForm.Run(); err != nil || iconOption == "" {
			return
		}

		var iconName string
		var errIcon error

		switch iconOption {
		case "auto":
			iconName, errIcon = iconManager.DownloadIcon(finalURL, app.Name)
			if errIcon != nil {
				logger.Debug("No se pudo descargar icono automático: %v", errIcon)
				manualSource := selectIconSource()
				if manualSource == "" {
					return
				}
				if strings.HasPrefix(manualSource, "http://") || strings.HasPrefix(manualSource, "https://") {
					iconName, errIcon = iconManager.DownloadIconFromURL(manualSource, app.Name)
				} else {
					iconName, errIcon = iconManager.CopyIconFromPath(manualSource, app.Name)
				}
			}
		case "url":
			iconURL := promptIconURL()
			if iconURL == "" {
				return
			}
			iconName, errIcon = iconManager.DownloadIconFromURL(iconURL, app.Name)
		case "file":
			iconPath := promptIconPath()
			if iconPath == "" {
				return
			}
			iconName, errIcon = iconManager.CopyIconFromPath(iconPath, app.Name)
		}

		if errIcon != nil {
			fmt.Fprintf(os.Stderr, "Error con el icono: %v\n", errIcon)
			return
		}

		if iconName != "" {
			app.Icon = iconName
		}
	}

	// Actualizar .desktop
	browserCmd, err := browser.SelectBrowser()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	logger.Debug("Navegador seleccionado para edición: %s", browserCmd)

	desktopManager := webapp.NewDesktopManagerWithIcons(paths.ApplicationsDir, paths.IconsDir)
	// Eliminar el .desktop previo para asegurar recreación limpia
	_ = desktopManager.RemoveDesktopFile(name)
	if err := desktopManager.CreateDesktopFile(app, browserCmd); err != nil {
		fmt.Fprintf(os.Stderr, "Error actualizando .desktop: %v\n", err)
		return
	}

	// Guardar cambios
	if err := store.Add(app); err != nil {
		fmt.Fprintf(os.Stderr, "Error guardando cambios: %v\n", err)
		return
	}

	fmt.Printf("✓ WebApp '%s' actualizada correctamente\n", name)
}

// deleteWebApp elimina una WebApp
func deleteWebApp(name string) {
	paths := config.GetPaths()
	store := webapp.NewStore(paths.WebappsJSON)

	// Si no se proporcionó nombre, listar para seleccionar
	if name == "" {
		apps, err := store.List()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return
		}

		if len(apps) == 0 {
			fmt.Println("No hay WebApps registradas")
			return
		}

		options := make([]huh.Option[string], 0, len(apps))
		for _, app := range apps {
			options = append(options, huh.NewOption(app.Name, app.Name))
		}

		var selected string
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Selecciona la WebApp a eliminar").
					Options(options...).
					Value(&selected),
			),
		)

		if err := form.Run(); err != nil || selected == "" {
			return
		}

		name = selected
	}

	// Confirmar eliminación
	var confirm bool
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("¿Eliminar '%s'?", name)).
				Affirmative("Eliminar").
				Negative("Cancelar").
				Value(&confirm),
		),
	)

	if err := confirmForm.Run(); err != nil || !confirm {
		return
	}

	// Obtener app para eliminar archivos
	app, err := store.Find(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	// Eliminar .desktop
	desktopManager := webapp.NewDesktopManagerWithIcons(paths.ApplicationsDir, paths.IconsDir)
	if err := desktopManager.RemoveDesktopFile(name); err != nil {
		logger.Debug("Error eliminando .desktop: %v", err)
	}

	// Eliminar icono
	if app.Icon != "" {
		iconPath := filepath.Join(paths.IconsDir, app.Icon)
		if err := os.Remove(iconPath); err != nil && !os.IsNotExist(err) {
			logger.Debug("Error eliminando icono: %v", err)
		}
	}

	// Eliminar del store
	if err := store.Remove(name); err != nil {
		fmt.Fprintf(os.Stderr, "Error eliminando WebApp: %v\n", err)
		return
	}

	fmt.Printf("✓ WebApp '%s' eliminada correctamente\n", name)
}

// syncRepo sincroniza con el repositorio dotfiles
func syncRepo() {
	paths := config.GetPaths()
	if err := paths.EnsureDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	// Seleccionar navegador antes de sincronizar
	browserCmd, err := browser.SelectBrowser()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	logger.Debug("Navegador seleccionado para sincronización: %s", browserCmd)

	repoSync := sync.NewRepoSync(
		paths.RepoDir,
		paths.ApplicationsDir,
		paths.IconsDir,
		paths.WebappsJSON,
	)

	fmt.Println("Sincronizando con el repositorio dotfiles...")
	if err := repoSync.Sync(browserCmd); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}

	fmt.Println("✓ Sincronización completada")
}
