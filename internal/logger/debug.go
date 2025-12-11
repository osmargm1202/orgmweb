package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	debugEnabled = false
	logFile      *os.File
)

// Init inicializa el logger con el flag de debug
func Init(enableDebug bool) error {
	debugEnabled = enableDebug
	
	if !enableDebug {
		return nil
	}
	
	// Crear directorio de logs si no existe
	logsDir := filepath.Join(os.Getenv("HOME"), ".local", "share", "orgmweb", "logs")
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return err
	}
	
	// Crear archivo de log con timestamp
	timestamp := time.Now().Format("20060102-150405")
	logPath := filepath.Join(logsDir, fmt.Sprintf("orgmweb-%s.log", timestamp))
	
	var err error
	logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	
	return nil
}

// Debug imprime un mensaje de debug si está habilitado
func Debug(format string, args ...interface{}) {
	if !debugEnabled {
		return
	}
	
	msg := fmt.Sprintf("[orgmweb][debug] %s\n", fmt.Sprintf(format, args...))
	
	// Escribir a archivo
	if logFile != nil {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		logFile.WriteString(fmt.Sprintf("[%s] %s", timestamp, msg))
		logFile.Sync()
	}
	
	// También imprimir a consola
	fmt.Fprintf(os.Stderr, msg)
}

// Close cierra el archivo de log
func Close() {
	if logFile != nil {
		logFile.Close()
	}
}


