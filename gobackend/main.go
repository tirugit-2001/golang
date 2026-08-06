package main

import (
	"gobackend/routes"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main(){
	router:=gin.Default()
	router.GET("/health",func(c *gin.Context){
		c.JSON(http.StatusOK,gin.H{"message":"Server is running"})
	})
	router.GET("/products",routes.GetProducts)
	router.POST("/products",routes.CreateProduct)
	router.PUT("/products/:id",routes.UpdateProduct)
	router.DELETE("/products/:id",routes.DeleteProduct)
	router.Run(":8080")
}