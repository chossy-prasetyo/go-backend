package main

import (
	"fmt"
	"go-contact/app"
)

func main() {

	config, err := app.LoadConfig()
	if err != nil {
		panic(err)
	}

	db, err := app.NewDB(config)
	if err != nil {
		panic(err)
	}

	server := app.NewServer(config, db)
	fmt.Println("Run on port " + config.Port + "...")
	err = server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
