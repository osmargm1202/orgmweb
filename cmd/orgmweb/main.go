package main

import (
	"fmt"
	"os"

	"orgmweb/internal/logger"

	"github.com/spf13/cobra"
)

var (
	debugFlag bool
	rootCmd   = &cobra.Command{
		Use:   "orgmweb",
		Short: "Gestor de WebApps para Linux",
		Long:  "orgmweb es una herramienta CLI para crear y gestionar aplicaciones web como apps de escritorio en Linux",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if err := logger.Init(debugFlag); err != nil {
				fmt.Fprintf(os.Stderr, "Error inicializando logger: %v\n", err)
			}
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) {
			logger.Close()
		},
	}
)

func init() {
	rootCmd.PersistentFlags().BoolVarP(&debugFlag, "debug", "d", false, "Habilitar logs de debug")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}


