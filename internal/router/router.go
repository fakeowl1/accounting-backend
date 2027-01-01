package routers

import (
	"accounting-backend/cmd/docs"
	"accounting-backend/internal/api"
	"accounting-backend/internal/database"
	"accounting-backend/internal/model"
	"accounting-backend/internal/service"
	"errors"
	"fmt"
	"time"

	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if apiErr, ok := errors.AsType[*model.ApiError](err); ok {
				c.JSON(apiErr.Code, err)
			} else {
				c.JSON(http.StatusInternalServerError, map[string]any{
					"error": "Internal Server Error",
				})
			}
		}
	}
}

func RequestLogger(param gin.LogFormatterParams) string {
	return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
		param.ClientIP,
		param.TimeStamp.Format(time.RFC1123),
		param.Method,
		param.Path,
		param.Request.Proto,
		param.StatusCode,
		param.Latency,
		param.Request.UserAgent(),
		param.ErrorMessage,
	)
}

func AuthMiddleware(tokenSrv *service.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("x-token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API token required"})
			c.Abort()
			return
		}

		user, err := tokenSrv.FindUserByToken(c, token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("currentUser", user)

		c.Next()
	}
}

func Router(db *database.GormDatabase) *gin.Engine {
	r := gin.New()
	r.Use(ErrorHandler())
	r.Use(gin.LoggerWithFormatter(RequestLogger))

	docs.SwaggerInfo.BasePath = "/"

	tokenService := service.NewTokenService(db)
	userService := service.NewUserService(db)
	accountService := service.NewAccountService(db)
	transactionService := service.NewTransactionService(db)
	userAPI := api.NewUserAPI(userService, tokenService, accountService)

	userRoute := r.Group("/user")
	{
		userRoute.POST("/signUp", userAPI.RegisterUser)
		userRoute.POST("/login", userAPI.AuthUser)
	}

	accountAPI := api.NewAccountAPI(tokenService, accountService)
	accountRoute := r.Group("/account")
	accountRoute.Use(AuthMiddleware(tokenService))
	{
		accountRoute.GET("", accountAPI.GetAccountDetails)
	}

	transactionAPI := api.NewTransactionAPI(tokenService, transactionService)
	transactionRoute := r.Group("/transaction")
	transactionRoute.Use(AuthMiddleware(tokenService))
	{
		transactionRoute.POST("/income", transactionAPI.UserIncome)
		transactionRoute.POST("/pay", transactionAPI.PayForCategory)

		// api/v1/transaction/list?limit=10&offset=20
		transactionRoute.GET("/list", transactionAPI.GetUserTransactions)
	}

	r.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
