package main

import (
	"context"
	"cyber_biblio_base/database"
	"cyber_biblio_base/routers"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	// Conexión a base de datos
	err := database.Connect()
	if err != nil {
		panic(err)
	}

	// Configurar rutas (IMPORTANTE: esto debe usar http.DefaultServeMux)
	routers.SetupRoutes()

	// Crear servidor HTTP
	server := &http.Server{
		Addr:    ":8081",
		Handler: nil, // usa http.DefaultServeMux (el que usa tu routers)
	}

	// Canal para señales del sistema (CTRL+C / Stop)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Ejecutar servidor en goroutine
	go func() {
		fmt.Println("Servidor ejecutándose en http://localhost:8081")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error en servidor: %v", err)
		}
	}()

	// Esperar señal de parada
	<-stop

	fmt.Println("\nApagando servidor...")

	// Shutdown con timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error al cerrar servidor: %v", err)
	}

	fmt.Println("Servidor detenido correctamente")
}
