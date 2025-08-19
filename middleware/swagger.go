package middleware

import (
	"go-gin-api/docs"
)

func Swagger() {

	// Swagger setup
	docs.SwaggerInfo.Title = "Example API"
	docs.SwaggerInfo.Description = "This is a sample server for a Go Gin API."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http"}
}
