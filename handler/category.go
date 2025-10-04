package handler

import (
	"finalProject4/dto"
	"finalProject4/pkg/errs"
	"finalProject4/service"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type categoryHandler struct {
	categoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) categoryHandler {
	return categoryHandler{categoryService: categoryService}
}

// CreateCategory godoc
// @Summary Buat kategori baru
// @Description Membuat kategori baru (admin saja)
// @Tags Categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.NewCategoryRequest true "Payload Kategori"
// @Success 201 {object} dto.NewCategoryResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /categories/ [post]
func (ch *categoryHandler) CreateCategory(c *gin.Context) {
	var category dto.NewCategoryRequest
	if err := c.ShouldBindJSON(&category); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	res, err := ch.categoryService.CreateCategory(&category)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// GetCategories godoc
// @Summary List kategori
// @Description Mengambil semua kategori beserta produk di dalamnya (admin saja)
// @Tags Categories
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []dto.GetCategoriesWithProducts
// @Failure 401 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /categories/ [get]
func (ch *categoryHandler) GetCategories(c *gin.Context) {
	res, err := ch.categoryService.GetCategories()
	fmt.Println(res)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusOK, res.Data)
}

// UpdateCategory godoc
// @Summary Update kategori
// @Description Update data kategori (admin saja)
// @Tags Categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param categoryId path int true "ID Kategori"
// @Param body body dto.NewCategoryRequest true "Payload Kategori"
// @Success 200 {object} dto.UpdateCategoryResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /categories/{categoryId} [patch]
func (ch *categoryHandler) UpdateCategory(c *gin.Context) {
	var category dto.NewCategoryRequest
	if err := c.ShouldBindJSON(&category); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}
	param := c.Param("categoryId")
	categoryId, _ := strconv.Atoi(param)
	res, err := ch.categoryService.UpdateCategory(categoryId, &category)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// DeleteCategory godoc
// @Summary Hapus kategori
// @Description Hapus kategori (admin saja)
// @Tags Categories
// @Security BearerAuth
// @Param categoryId path int true "ID Kategori"
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /categories/{categoryId} [delete]
func (ch *categoryHandler) DeleteCategory(c *gin.Context) {
	param := c.Param("categoryId")
	categoryId, _ := strconv.Atoi(param)
	err := ch.categoryService.DeleteCategory(categoryId)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "category has been successfully deleted",
	})
}