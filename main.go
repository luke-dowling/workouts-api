package main

import (
	"github.com/luke-dowling/workouts-api/internal/app"
)

func main() {
	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}

	app.Logger.Println("We are running our app")
}
