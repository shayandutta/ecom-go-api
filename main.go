package main

import (
	"go-ecommerce-app/config"
	"go-ecommerce-app/internal/api"
	"log"
)


func main(){
	cfg, err := config.SetupEnv()

	if err != nil {
		log.Fatalf("Config file is not loaded properly: %v\n", err)
	}
	api.StartServer(cfg)
}

//data types in go
//basic types : primitive types: int, float64, string, bool
//composite types: array, slice, map, struct
//pointer types: *int, *string, *bool
