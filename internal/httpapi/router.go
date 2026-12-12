package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"strings"

	"buy-ticket/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SwaggerScope 決定服務公開文件中包含哪些路由。
type SwaggerScope int

const (
	AllSwagger SwaggerScope = iota
	BookingSwagger
	AdminSwagger
)

// RegisterCommonRoutes 註冊共用 HTTP middleware、健康檢查、Swagger 與 pprof。
func RegisterCommonRoutes(router gin.IRouter, pprofEnabled bool, scope SwaggerScope) error {
	router.Use(RecoveryMiddleware())
	router.Use(RequestIDMiddleware())
	router.Use(RequestLoggingMiddleware())

	router.GET("/healthz", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	if pprofEnabled {
		registerPprofRoutes(router)
		slog.Info("pprof routes enabled")
	}
	swagger, err := swaggerDocument(scope)
	if err != nil {
		return err
	}
	ui := ginSwagger.WrapHandler(swaggerFiles.Handler)
	router.GET("/swagger/*any", func(ctx *gin.Context) {
		if ctx.Param("any") == "/doc.json" {
			ctx.Data(http.StatusOK, "application/json; charset=utf-8", swagger)
			return
		}
		ui(ctx)
	})
	return nil
}

func swaggerDocument(scope SwaggerScope) ([]byte, error) {
	document := []byte(docs.SwaggerInfo.ReadDoc())
	if scope == AllSwagger {
		return document, nil
	}
	var spec map[string]json.RawMessage
	if err := json.Unmarshal(document, &spec); err != nil {
		return nil, err
	}
	var paths map[string]json.RawMessage
	if err := json.Unmarshal(spec["paths"], &paths); err != nil {
		return nil, err
	}
	for path := range paths {
		admin := path == "/admin" || strings.HasPrefix(path, "/admin/")
		if admin != (scope == AdminSwagger) {
			delete(paths, path)
		}
	}
	filtered, err := json.Marshal(paths)
	if err != nil {
		return nil, err
	}
	spec["paths"] = filtered
	return json.Marshal(spec)
}

func registerPprofRoutes(router gin.IRouter) {
	router.GET("/debug/pprof/", gin.WrapF(pprof.Index))
	router.GET("/debug/pprof/cmdline", gin.WrapF(pprof.Cmdline))
	router.GET("/debug/pprof/profile", gin.WrapF(pprof.Profile))
	router.GET("/debug/pprof/symbol", gin.WrapF(pprof.Symbol))
	router.POST("/debug/pprof/symbol", gin.WrapF(pprof.Symbol))
	router.GET("/debug/pprof/trace", gin.WrapF(pprof.Trace))
	router.GET("/debug/pprof/:profile", func(ctx *gin.Context) {
		pprof.Handler(ctx.Param("profile")).ServeHTTP(ctx.Writer, ctx.Request)
	})
}
