// Package api builds the HTTP server: the unversioned routes (health check, Swagger UI)
// and every API version, each mounted from its own sub-package (v1, …).
package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	v1 "github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/v1"
	v1swagger "github.com/jorgeloch/expreses_tracker/core/internal/presentation/docs/v1/swagger"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// apiPrefix is the path every API version lives under (/api/v1, /api/v2, …).
const apiPrefix = "/api/"

// Deps are what the router needs: one Deps per API version plus the system routes.
type Deps struct {
	V1 v1.Deps

	// Health checks the dependencies (e.g. the database) for GET /healthz.
	Health func(ctx context.Context) error
	// ServeDocs exposes the OpenAPI doc and Swagger UI of each version at
	// /swagger/<version>/index.html.
	ServeDocs bool
	// TrustedProxies are the IPs and CIDRs whose X-Forwarded-For is believed when finding the
	// client IP. Empty trusts no proxy: the TCP peer is the client (Gin's default would trust
	// everyone and let clients pick their rate-limit bucket).
	TrustedProxies []string
}

// NewRouter builds the Gin engine with every route. It fails on an invalid proxy address.
//
//	GET  /healthz
//	GET  /swagger/v1/*any   (when Deps.ServeDocs)
//	     /api/v1/...        (see v1.Mount)
func NewRouter(deps Deps) (*gin.Engine, error) {
	r := gin.New()
	// Always set, so the default of trusting every proxy never applies.
	if err := r.SetTrustedProxies(deps.TrustedProxies); err != nil {
		return nil, fmt.Errorf("trusted proxies: %w", err)
	}
	r.Use(gin.Logger(), gin.Recovery(), shared.SecurityHeaders(apiPrefix))
	r.HandleMethodNotAllowed = true

	r.GET("/healthz", health(deps.Health))
	if deps.ServeDocs {
		r.GET("/swagger/v1/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
			ginSwagger.InstanceName(v1swagger.SwaggerInfov1.InstanceName())))
	}

	v1.Mount(r, deps.V1)
	// Unknown routes and methods answer with the error envelope too.
	r.NoRoute(func(c *gin.Context) {
		shared.WriteError(c, http.StatusNotFound, "not_found", "no route for "+c.Request.Method+" "+c.Request.URL.Path)
	})
	r.NoMethod(func(c *gin.Context) {
		shared.WriteError(c, http.StatusMethodNotAllowed, "method_not_allowed", c.Request.Method+" is not allowed on "+c.Request.URL.Path)
	})
	return r, nil
}

// health handles GET /healthz → 200 {"status":"ok"}, or 503 when a dependency is down.
// It is outside the versioned API, so it isn't in the OpenAPI doc.
func health(check func(context.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if check != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := check(ctx); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
