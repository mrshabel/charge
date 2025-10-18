package handler

import (
	"charge/internal/model"
	"charge/internal/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req model.RegisterUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, model.ErrorResponse{
			Message: "Failed to validate data",
			Detail:  err.Error(),
		})
		return
	}

	user, err := h.userService.CreateUser(&model.User{
		Email:       req.Email,
		Username:    req.Username,
		PhoneNumber: req.PhoneNumber,
		AccountID:   req.AccountID,
	})
	if err != nil {
		log.Println("Create user error:", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Message: "Failed to register account"})
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse{
		Message: "Account registration successful",
		Data:    user,
	})
}

func (h *UserHandler) Update(c *gin.Context) {
	accountID := c.Param("id")
	var req model.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, model.ErrorResponse{
			Message: "Invalid input data",
			Detail:  err.Error(),
		})
		return
	}

	user, err := h.userService.UpdateUserByAccountID(accountID, &model.User{
		AccountID:   req.AccountID,
		Email:       req.Email,
		Username:    req.Username,
		PhoneNumber: req.PhoneNumber,
	})
	if err != nil {
		log.Println("Update user error:", err)
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Message: "Failed to update account",
		})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{
		Message: "Account updated successfully",
		Data:    user,
	})
}
