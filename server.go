package main

import (
	"io"
	"net/http"
	"os"

	"github.com/OAlicio/golang-gin-poc/controller"
	"github.com/OAlicio/golang-gin-poc/middlewares"
	"github.com/OAlicio/golang-gin-poc/service"
	"github.com/gin-gonic/gin"
	gindump "github.com/tpkeeper/gin-dump"
)

var (
	videoService    service.VideoService       = service.New()
	videoController controller.VideoController = controller.New(videoService)
)

func setUpLogOutput() {
	file, error := os.Create("gin.log")
	if error == nil {
		gin.DefaultWriter = io.MultiWriter(file, os.Stdout)
	}
}

func main() {

	setUpLogOutput()

	server := gin.New()

	//server.Use(gin.Recovery()) //Recovery Middleware
	//server.Use(gin.Logger())
	// Or
	server.Use(gin.Recovery(), middlewares.Logger(),
		middlewares.BasicAuth(), gindump.Dump())

	server.GET("/videos", func(ctx *gin.Context) {
		ctx.JSON(200, videoController.FindAll())
	})

	server.POST("/videos", func(ctx *gin.Context) {
		err := videoController.Save(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		} else {
			ctx.JSON(http.StatusOK, gin.H{"message": "The input is valid"})
		}
	})

	server.Run(":8080")
}
