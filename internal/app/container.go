package app

import (
	"main/internal/handler"
	"main/internal/infrastructure/db"
	"main/internal/repository"
	"main/internal/service"
)

type Container struct {
	UserHandler *handler.UserHandler
}

func BuildContainer() *Container {
	database := db.NewPostgres()

	userRepo := repository.NewUserRepository(database)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	return &Container{
		UserHandler: userHandler,
	}
}
