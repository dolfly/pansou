package web

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:generate npm run build

//go:embed all:dist/*
var distFS embed.FS

func NoRoute() gin.HandlerFunc {
	return func(c *gin.Context) {
		subFS, err := fs.Sub(distFS, "dist")
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		http.FileServer(http.FS(subFS)).ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}
