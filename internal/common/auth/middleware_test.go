package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/trace"
)

func newTestServer(t *testing.T) (*gin.Engine, *cauth.Store, *redis.Client) {
	t.Helper()
	mini := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	store := cauth.NewStore(rdb, time.Hour)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(trace.Middleware())
	router.Use(cauth.Middleware(store))
	router.GET("/api/v1/health", func(c *gin.Context) { api.OK(c, gin.H{"status": "UP"}) })
	router.GET("/api/v1/protected", func(c *gin.Context) { api.OK(c, gin.H{"ok": true}) })
	router.POST("/api/v1/tenant/switch", func(c *gin.Context) { api.OK(c, nil) })
	router.GET("/api/v1/platform/test", func(c *gin.Context) { api.OK(c, nil) })
	return router, store, rdb
}

func TestUnauthorizedReturns401AndCode1001(t *testing.T) {
	router, _, _ := newTestServer(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, float64(1001), body["code"])
	assert.NotEmpty(t, w.Header().Get(trace.Header))
	assert.Equal(t, w.Header().Get(trace.Header), body["traceId"])
}

func TestLoggedInWithoutTenantGets2202(t *testing.T) {
	router, store, _ := newTestServer(t)
	token, err := store.Create(context.Background(), cauth.Session{UserID: 9, NeedSelectTenant: true})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, float64(2202), body["code"])
	assert.Equal(t, "请先选择要进入的空间", body["message"])
}

func TestBusinessRouteWithTenantWorks(t *testing.T) {
	router, store, _ := newTestServer(t)
	tenantID := int64(1)
	token, err := store.Create(context.Background(), cauth.Session{UserID: 9, TenantID: &tenantID})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Trace-Id", "trace-test-1")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, float64(0), body["code"])
	assert.Equal(t, "trace-test-1", body["traceId"])
	assert.Equal(t, "trace-test-1", w.Header().Get(trace.Header))
}

func TestPlatformRouteRequiresPlatformAdmin(t *testing.T) {
	router, store, _ := newTestServer(t)
	tenantID := int64(1)
	token, err := store.Create(context.Background(), cauth.Session{UserID: 9, TenantID: &tenantID})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestHealthIsPublic(t *testing.T) {
	router, _, _ := newTestServer(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
