package main

import (
	"context"
	"dapr-tutorial/internal/user/model"
	"dapr-tutorial/internal/user/repository"
	"dapr-tutorial/internal/user/service"
	"dapr-tutorial/pkg/config"
	"dapr-tutorial/pkg/db/mongo"
	"flag"
	"fmt"
)

var (
	addr = flag.String("addr", ":8090", "the address to listen on")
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

	usrRepo := repository.NewUserRepository(db.Database())
	usrSvc := service.NewUserService(usrRepo)

	u, err := usrSvc.CreateUser(context.Background(), model.User{
		Name:  "test1",
		Email: "test1@gmail.com",
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(u)

}
