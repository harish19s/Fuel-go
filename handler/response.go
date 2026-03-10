package handler

import (
	"net/http"
	"fuel-go/core/domain"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func newResponse(success bool, message string, data any) Response {
	return Response{
		Status:  success,
		Message: message,
		Data:    data,
	}

}

type ErrorResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

func newErrorResponse(message string) ErrorResponse {
	return ErrorResponse{

		Status:  false,
		Message: message,
	}
}

type Register struct {
	Name    string `json:"name"`
	Phone   int64  `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
	Pincode int    `json:"pincode"`
	State   string `json:"state"`
}

func newRegisterResponse(r *domain.Reg) Register {
	return Register{
		Name:    r.Name,
		Phone:   r.Phone,
		Email:   r.Email,
		Address: r.Address,
		Pincode: r.Pincode,
		State:   r.State,
	}
}

type Order struct {
	OrderId          int     `json:"orderid"`
	SareeName        string  `json:"sareename"`
	Email            string  `json:"email"`
	Pincode          int64   `json:"pincode"`
	Phone            int64   `json:"phone"`
	AlternatePhone   int64   `json:"alternatephone"`
	Address          string  `json:"address"`
	AlternateAddress string  `json:"alternateaddress"`
	Quantity         int     `json:"quantity"`
	TotalAmount      float64 `json:"totalamount"`
	Deleteflag       bool    `json:"delete"`
	Approveflag      bool    `json:"approve"`
	Image            string  `json:"image"`
	Cancel           bool    `json:"cancel"`
}

func HandleSuccess(r *gin.Context, data any) {
	rsp := newResponse(true, "Success", data)
	r.JSON(http.StatusOK, rsp)
}

func HandleFailure(r *gin.Context, data any) {
	rsp := newResponse(false, "Failure", data)
	r.JSON(http.StatusBadRequest, rsp)
}
