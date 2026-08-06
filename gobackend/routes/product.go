package routes

import (
	"net/http"

	"gobackend/models"

	"github.com/gin-gonic/gin"
)

var products = []models.Product{}

// GET /products
func GetProducts(c *gin.Context) {
	c.JSON(http.StatusOK,products)
}

// POST /products
func CreateProduct(c *gin.Context) {

	var product models.Product

	if err := c.BindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}

	products = append(products, product)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Products added successfully",
		"data":    product,
	})
}

// PUT /products/:id
func UpdateProduct(c *gin.Context) {

	id := c.Param("id")

	var updatedProduct models.Product

	if err := c.BindJSON(&updatedProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
		})
		return
	}

	for index, product := range products {

		if product.ID == id {

			products[index].Name = updatedProduct.Name
			products[index].Price = updatedProduct.Price

			c.JSON(http.StatusOK, gin.H{
				"message": "Product updated successfully",
				"data":    products[index],
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "Product not found",
	})
}

// DELETE /products/:id
func DeleteProduct(c *gin.Context) {

	id := c.Param("id")

	for index, product := range products {

		if product.ID == id {

			products = append(products[:index], products[index+1:]...)

			c.JSON(http.StatusOK, gin.H{
				"message": "Product deleted successfully",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "Product not found",
	})
}