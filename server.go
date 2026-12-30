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

	//Generate css and get html content
	server.Static("/css", "./templates/css")
	server.LoadHTMLGlob("templates/*.html")

	//server.Use(gin.Recovery()) //Recovery Middleware
	//server.Use(gin.Logger())
	// Or
	server.Use(gin.Recovery(), middlewares.Logger(),
		middlewares.BasicAuth(), gindump.Dump())

	apiRoutes := server.Group("/api")
	{
		apiRoutes.GET("/videos", func(ctx *gin.Context) {
			ctx.JSON(200, videoController.FindAll())
		})

		apiRoutes.POST("/videos", func(ctx *gin.Context) {
			err := videoController.Save(ctx)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"error": err.Error(),
				})
			} else {
				ctx.JSON(http.StatusOK, gin.H{"message": "The input is valid"})
			}
		})
	}
	viewRoutes := server.Group("/view")
	{
		viewRoutes.GET("/videos", videoController.ShowAll)
	}

	server.Run(":8080")
}
