package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Strunck/uv4_portal/state"
	"github.com/Strunck/uv4_portal/web"
)

func main() {
	log.Println("Starte uv4 Portal!")

	// ------------------------- Init go routines ----------------------------------
	// Channel für Fehler und Signale
	errCh := make(chan error, 1)
	// Root context for the whole application
	//rootctx := context.Background()

	// ----------------------- Run Setup from file an .env --------------------

	// -------------------------  WEB SERVER ---------------------------------------
	go func() {
		var s state.Session
		log.Println("Starting Webserver port 8080")
		srv, err := web.ServeHttp(&s)
		if err != nil {
			errCh <- fmt.Errorf("error starting HTTP server: %w", err)
			return
		}
		errCh <- http.ListenAndServe(":8080", srv)
	}()

	// ---------------------
	select {
	case err := <-errCh:
		if err != nil {
			log.Printf("main.go rror: %v\n", err)
		}
	case <-make(chan struct{}): // Blockiert die Hauptfunktion
	}

	log.Println("Main Programm Done")

}
