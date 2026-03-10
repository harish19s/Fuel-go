package handler

import (
	"fmt"
	"fuel-go/core/domain"

	repo "fuel-go/repo"

	"github.com/gin-gonic/gin"
)

type RegHandler struct {
	rr repo.RegRepository
}

func NewRegHandler(rr repo.RegRepository) *RegHandler {
	return &RegHandler{
		rr,
	}
}

type CreateReg struct {
	Name     string `json:"name" validate:"required"`
	Phone    int64  `json:"phone" validate:"required,min=10"`
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required,min=6"`
}

func (r *RegHandler) CreateReg(c *gin.Context) {
	var r2 CreateReg

	err := c.ShouldBindJSON(&r2)
	if err != nil {
		fmt.Println("error in handler")
	}

	register := domain.Reg{
		Name:     r2.Name,
		Phone:    r2.Phone,
		Email:    r2.Email,
		Password: r2.Password,
	}
	reg, _ := r.rr.CreateReg(c, &register)

	if reg != nil {
		HandleSuccess(c, "regester sucessful")
	} else {
		HandleFailure(c, "This email already regestered")
	}
}

type Login struct {
	Email    string `uri:"email"`
	Password string `uri:"password"`
}

func (r *RegHandler) LoginUser(ctx *gin.Context) {
	var req Login
	if err := ctx.ShouldBindUri(&req); err != nil {
		fmt.Println("error in handler")
		return
	}

	iscorrect := r.rr.Login(ctx, req.Email, req.Password)

	// Check if the OTP is valid or not
	if iscorrect == 1 {

		HandleFailure(ctx, "your not regestered please regester")
	}
	if iscorrect == 2 {

		HandleFailure(ctx, "password incorrect")
	}
	if iscorrect == 3 {

		HandleFailure(ctx, "email incorrect please enter correct email")
	}
	if iscorrect == 4 {

		HandleFailure(ctx, "Login successfully")
	}
}
