package main

import (
	"dapr-tutorial/pkg/config"
	"dapr-tutorial/pkg/db/mongo"
	"fmt"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	fmt.Printf("%v\n", cfg)

	db, err := mongo.NewMongo(cfg.MongoConfig)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := db.Disconnect(); err != nil {
			panic(err)
		}
	}()

	fmt.Println("Connected to MongoDB!")
}
