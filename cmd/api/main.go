package main

import (
	app2 "authenticationProject/internal/app"
	"authenticationProject/internal/httpserver"
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Hello from IntenseP")
	ctx := context.Background()
	app, err := app2.New(ctx)
	if err != nil {
		log.Fatalf("app2.New err:%w", err)
	}
	defer func() {
		if err := app.CloseConnection(ctx); err != nil {
			log.Print("Error closing the app")
		}
	}()
	router := httpserver.NewRouter(app)
	httpserver := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Print("Running on this address: %s", httpserver.Addr)
	if err := httpserver.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			log.Println("http server closed under request")
			return
		}
		log.Fatalf("http server closed unexpectedly: %v", err)
	}

}
