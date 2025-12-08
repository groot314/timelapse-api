package main

import (
	"log"
	"net/http"
	"timelapse/internal/photos"
)

func (app *application) Routes() http.Handler {
	mux := http.NewServeMux()

	photoService := photos.NewService()
	photoHanlder := photos.NewHanlder(photoService)
	mux.HandleFunc("POST /", photoHanlder.PostPhotosHandler)

	return mux
}

func (app *application) Start(h http.Handler) {
	server := http.Server{
		Addr:    app.config.addr,
		Handler: h,
	}

	log.Println("Server starting at", app.config.addr)
	log.Fatal(server.ListenAndServe())

}

type application struct {
	config config
}

type config struct {
	addr string
}
