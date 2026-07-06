package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
)

func requestContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)
		c.Next()
	}
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			"request_id", c.GetString("request_id"),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
	}
}

const authContextKey = "auth_context"

func requireAuth(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if raw == header {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			c.Abort()
			return
		}
		claims, err := authSvc.VerifyAccess(raw)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid access token"})
			c.Abort()
			return
		}
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid access token subject"})
			c.Abort()
			return
		}
		authCtx, err := authSvc.BuildContext(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "inactive or invalid user"})
			c.Abort()
			return
		}
		c.Set(authContextKey, authCtx)
		c.Set("user_id", authCtx.UserID.String())
		c.Set("tenant_id", authCtx.TenantID.String())
		c.Next()
	}
}

func requireTenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := currentAuth(c)
		if !ok || authCtx.TenantID == uuid.Nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing tenant context"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func requireBranch(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := currentAuth(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth context"})
			c.Abort()
			return
		}
		rawBranchID := c.GetHeader("X-Branch-ID")
		if rawBranchID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing X-Branch-ID"})
			c.Abort()
			return
		}
		branchID, err := uuid.Parse(rawBranchID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid X-Branch-ID"})
			c.Abort()
			return
		}
		allowed, err := authSvc.HasBranchAccess(c.Request.Context(), authCtx, branchID)
		if err != nil || !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "branch_access_denied"})
			c.Abort()
			return
		}
		c.Set("branch_id", branchID.String())
		c.Next()
	}
}

func requirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := currentAuth(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth context"})
			c.Abort()
			return
		}
		if authCtx.IsSystemAdmin || authz.Contains(authCtx.Permissions, permission) {
			c.Next()
			return
		}
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "permission_denied",
			"message": "missing permission: " + permission,
		})
		c.Abort()
	}
}

func requireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := currentAuth(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth context"})
			c.Abort()
			return
		}
		if authCtx.IsSystemAdmin {
			c.Next()
			return
		}
		for _, permission := range permissions {
			if authz.Contains(authCtx.Permissions, permission) {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "permission_denied",
			"message": "missing one of required permissions",
		})
		c.Abort()
	}
}

func requireSystemAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := currentAuth(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth context"})
			c.Abort()
			return
		}
		if authCtx.IsSystemAdmin {
			c.Next()
			return
		}
		c.JSON(http.StatusForbidden, gin.H{"error": "system_admin_required"})
		c.Abort()
	}
}

func currentAuth(c *gin.Context) (auth.AuthContext, bool) {
	value, ok := c.Get(authContextKey)
	if !ok {
		return auth.AuthContext{}, false
	}
	authCtx, ok := value.(auth.AuthContext)
	return authCtx, ok
}
