package main

import (
	"go-gin-api/config"
	"go-gin-api/middleware"
	"go-gin-api/routes"
	"log"
	"time"

	"github.com/gin-contrib/cors"
)

func main() {
	config.LoadEnv()
	config.InitDB()
	router := routes.IndexRouter()
	//Swagger setup
	middleware.Swagger()
	/**********CORS CONFIGURATION START***********/
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"put", "patch", "get", "post"},
		AllowHeaders: []string{"token"},
		// AllowOriginFunc: func(origin string) bool {
		// 	return origin == "https://github.com"
		// },
		MaxAge:           12 * time.Hour,
		AllowCredentials: true, //AllowCredentials indicates whether the request can include user credentials like cookies, HTTP authentication or client side SSL certificates.

	}))
	/**********CORS CONFIGURATION END*************/

	// Add helmet-style security headers
	// router.Use(middleware.Helmet())
	//Add Error Handler
	router.Use(middleware.CustomErrorHandler())
	router.SetTrustedProxies([]string{"127.0.0.1"})
	log.Printf("Server is running on http://127.0.0.1:%s", config.AppConfig.Port)
	router.Run(":" + config.AppConfig.Port)
}
