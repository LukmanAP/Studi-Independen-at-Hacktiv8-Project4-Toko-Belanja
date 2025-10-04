package handler

import (
	"finalProject4/dto"
	"finalProject4/pkg/errs"
	"finalProject4/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type userHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) userHandler {
	return userHandler{userService: userService}
}

// CreateUser godoc
// @Summary Register user baru
// @Description Mendaftarkan user baru dengan email unik dan password di-hash
// @Tags Users
// @Accept json
// @Produce json
// @Param body body dto.NewUserRequest true "Payload User"
// @Success 201 {object} dto.NewUserResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /users/register [post]
func (us *userHandler) CreateUser(c *gin.Context) {
	var u dto.NewUserRequest

	if err := c.ShouldBindJSON(&u); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	resp, err := us.userService.CreateUser(u)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// Login godoc
// @Summary Login user
// @Description Login dan mendapatkan JWT token untuk akses endpoint terlindungi
// @Tags Users
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Payload Login"
// @Success 200 {object} dto.LoginResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /users/login [post]
func (us *userHandler) Login(c *gin.Context) {
	var u dto.LoginRequest

	if err := c.ShouldBindJSON(&u); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	resp, err := us.userService.Login(u)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Topup godoc
// @Summary Topup saldo user
// @Description Menambah saldo user. Saldo maksimum setelah topup 100.000.000.
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.TopUpRequest true "Payload Topup"
// @Success 200 {object} dto.TopUpResponse
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /users/topup [patch]
func (us *userHandler) Topup(c *gin.Context) {
	var u dto.TopUpRequest

	if err := c.ShouldBindJSON(&u); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	jwtClaims := c.MustGet("user").(jwt.MapClaims)
	u.ID = int(jwtClaims["id"].(float64))

	resp, err := us.userService.Topup(u)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
