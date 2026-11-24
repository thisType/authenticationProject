package httpserver

import (
	"authenticationProject/internal/app"
	"authenticationProject/internal/middleware"
	"authenticationProject/internal/user"

	"github.com/gin-gonic/gin"
)

func NewRouter(app *app.App) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.GET("/health", HealthHandler)

	repo := user.GetRepo(app.MongoDb)
	userSrv := user.NewUserService(repo, app.Config.JwtSecret)
	handler := user.NewUserHandler(userSrv)

	r.POST("/register", handler.RegisterUser)
	r.POST("/login", handler.LoginUser)

	g := r.Group("/api")
	g.Use(middleware.GetAuthRequired(app.Config.JwtSecret))

	g.GET("/files", func(c *gin.Context) {
		val, ok := c.Get("auth.userid")
		if !ok {
			val = "NotFound"
		}
		c.JSON(200, gin.H{
			"ok": "authorized",
			"id": val,
		})
	})

	return r
}
