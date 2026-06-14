package routes

import (
    "github.com/gin-gonic/gin"

    "be_portofolio/internal/handler"
)

func Setup(
    router *gin.Engine,
    profileHandler *handler.ProfileHandler,
) {

    api := router.Group("/api")

    {
        api.GET(
            "/profile",
            profileHandler.GetProfile,
        )

		  api.PUT(
            "/profile/:id",
            profileHandler.UpdateProfile,
        )
    }
}