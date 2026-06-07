package main

import (
	"backend-college-course/src/internal/config"

	"github.com/go-chi/chi"
)

func main() {
	router := chi.NewRouter()

	config, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	router.ListenAndServe(":%d", config.Port)
}
