package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/alireza-akbarzadeh/learn-go/pkg/config"
	"github.com/alireza-akbarzadeh/learn-go/pkg/handlers"
	"github.com/alireza-akbarzadeh/learn-go/pkg/render"
)

func main() {
	var app config.AppConfig
	tmpl, err := render.CreateTemplateCache()
	if err != nil {
		log.Fatalf("cannot create template cache: %v", err)
	}
	app.TemplateCache = tmpl
	app.UseCache = false
	render.NewTemplate(&app)

	port := flag.Int("port", 8080, "Port run on the sever")
	flag.Parse()

	repo := handlers.NewRepo(&app)
	handlers.NewHandlers(repo)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("🚀 Server starting on http://localhost%s\n", addr)

	// err = http.ListenAndServe(addr, nil)
	srv := &http.Server{
		Addr:    addr,
		Handler: routes(&app),
	}
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
