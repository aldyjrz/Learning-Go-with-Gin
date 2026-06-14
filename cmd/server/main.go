package main

import (
	"log"
		"github.com/joho/godotenv"

    "be_portofolio/config"
    "be_portofolio/internal/handler"
    "be_portofolio/internal/repository"
    "be_portofolio/internal/routes"
    "be_portofolio/internal/usecase"

    "github.com/gin-gonic/gin"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

    db := config.ConnectDB()

    profileRepo := repository.NewProfileRepository(db)

    profileUsecase := usecase.NewProfileUsecase(
        profileRepo,
    )

    profileHandler := handler.NewProfileHandler(
        profileUsecase,
        db,
    )

    router := gin.Default()

    routes.Setup(
        router,
        profileHandler,
    )

    router.Run(":8080")
}