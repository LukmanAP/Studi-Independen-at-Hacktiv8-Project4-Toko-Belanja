package handler

import (
	"finalProject4/dto"
	"finalProject4/pkg/errs"
	"finalProject4/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type transactionHandler struct {
	transactionService service.TransactionService
}

func NewTransactionHandler(transactionService service.TransactionService) transactionHandler {
	return transactionHandler{transactionService: transactionService}
}

// CreateTransaction godoc
// @Summary Buat transaksi pembelian
// @Description Membuat transaksi: mengurangi saldo, mengurangi stok, menambah sold_product_amount kategori
// @Tags Transactions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.NewTransactionHistoryRequest true "Payload Transaksi"
// @Success 201 {object} dto.TransactionHistoryBill
// @Failure 400 {object} errs.ErrorData
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /transactions/ [post]
func (th *transactionHandler) CreateTransaction(c *gin.Context) {
	var transactionPayload dto.NewTransactionHistoryRequest
	if err := c.ShouldBindJSON(&transactionPayload); err != nil {
		errBind := errs.NewUnprocessibleEntityError("invalid json request body")
		c.AbortWithStatusJSON(errBind.Status(), errBind)
		return
	}

	jwtClaims := c.MustGet("user").(jwt.MapClaims)
	transactionPayload.UserID = int(jwtClaims["id"].(float64))

	res, err := th.transactionService.CreateTransaction(&transactionPayload)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// GetTransactionUser godoc
// @Summary Daftar transaksi saya
// @Description Mengambil transaksi milik user yang login
// @Tags Transactions
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []dto.GetTransactionUser
// @Failure 401 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /transactions/my-transactions [get]
func (th *transactionHandler) GetTransactionUser(c *gin.Context) {
	jwtClaims := c.MustGet("user").(jwt.MapClaims)
	userId := int(jwtClaims["id"].(float64))
	res, err := th.transactionService.GetTransactionUser(userId)
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetTransactionAdmin godoc
// @Summary Daftar transaksi semua user
// @Description Mengambil semua transaksi (admin saja)
// @Tags Transactions
// @Security BearerAuth
// @Produce json
// @Success 200 {object} []dto.GetTransactionAdmin
// @Failure 401 {object} errs.ErrorData
// @Failure 500 {object} errs.ErrorData
// @Router /transactions/user-transactions [get]
func (th *transactionHandler) GetTransactionAdmin(c *gin.Context) {
	res, err := th.transactionService.GetTransactionAdmin()
	if err != nil {
		c.AbortWithStatusJSON(err.Status(), err)
		return
	}
	c.JSON(http.StatusOK, res)
}