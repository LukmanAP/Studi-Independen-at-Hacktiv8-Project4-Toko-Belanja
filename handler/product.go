package handler

import (
	"finalProject4/dto"
	"finalProject4/pkg/errs"
	"finalProject4/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type productHandler struct {
	productService service.ProductService
}

func NewProductHandler(productService service.ProductService) productHandler {
	return productHandler{productService: productService}
}

// CreateProduct godoc
// @Summary Buat produk baru
// @Description Membuat produk baru (admin saja)
// @Tags Products
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.NewProductRequest true "Payload Produk"
// @Success 201 {object} dto.NewProductResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /products/ [post]
func (ph *productHandler) CreateProduct(c *gin.Context) {
	var p dto.NewProductRequest

	if err := c.ShouldBindJSON(&p); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	resp, err := ph.productService.CreateProduct(p)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetProduct godoc
// @Summary List produk
// @Description Mengambil semua produk (butuh auth)
// @Tags Products
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []dto.GetProduct
// @Failure 401 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /products/ [get]
func (ph *productHandler) GetProduct(c *gin.Context) {
	resp, err := ph.productService.GetProducts()
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusOK, resp.Data)
}

// UpdateProduct godoc
// @Summary Update produk
// @Description Update data produk (admin saja)
// @Tags Products
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param productId path int true "ID Produk"
// @Param body body dto.UpdateProductRequest true "Payload Produk"
// @Success 200 {object} dto.UpdateProductResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /products/{productId} [put]
func (ph *productHandler) UpdateProduct(c *gin.Context) {
	var p dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&p); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	param := c.Param("productId")
	productId, _ := strconv.Atoi(param)
	p.ID = productId

	resp, err := ph.productService.UpdateProduct(p)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// DeleteProduct godoc
// @Summary Hapus produk
// @Description Hapus produk (admin saja)
// @Tags Products
// @Security BearerAuth
// @Param productId path int true "ID Produk"
// @Produce json
// @Success 200 {object} dto.DeleteProductsResponse
// @Failure 401 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /products/{productId} [delete]
func (ph *productHandler) DeleteProduct(c *gin.Context) {
	param := c.Param("productId")
	productId, _ := strconv.Atoi(param)

	resp, err := ph.productService.DeleteProduct(productId)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
