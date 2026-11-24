package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	srv *Service
}

func NewUserHandler(service *Service) *Handler {
	return &Handler{
		srv: service,
	}
}

func (h *Handler) RegisterUser(ginCtx *gin.Context) {
	var registerUser RegisterUser
	if err := ginCtx.Bind(&registerUser); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Json",
		})
		return
	}
	out, err := h.srv.RegisterUser(ginCtx, registerUser)
	if err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ginCtx.JSON(http.StatusOK, out)
}
func (h *Handler) LoginUser(ginCtx *gin.Context) {
	var loginUser LoginUser
	if err := ginCtx.Bind(&loginUser); err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Json",
		})
		return
	}
	out, err := h.srv.LoginUser(ginCtx, loginUser)
	if err != nil {
		ginCtx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	ginCtx.JSON(http.StatusOK, out)
}
