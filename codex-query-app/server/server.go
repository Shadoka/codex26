package server

import (
	"codex-query-app/api"
	"codex-query-app/tracing"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func StartServer() {
	r := gin.Default()

	//r.Use(traceHandler)
	r.Use(otelgin.Middleware(viper.GetString("app.name")))

	r.GET("/interpol/:name", func(c *gin.Context) {
		api.InterpolQuery(c)
	})

	r.Run("localhost:8081")
}

func traceHandler(c *gin.Context) {
	spanName := extractSpanName(c.Request.URL.Path)
	traceId := c.Request.Header.Get("TraceID")
	_, span := tracing.Tracer.Start(c, spanName, trace.WithAttributes(attribute.String("TraceID", traceId)))
	defer span.End()

	c.Next()
}

func extractSpanName(url string) string {
	url = strings.TrimPrefix(url, "/")
	slashIndex := strings.Index(url, "/")
	if slashIndex == -1 {
		return url
	}

	return url[:slashIndex]
}
