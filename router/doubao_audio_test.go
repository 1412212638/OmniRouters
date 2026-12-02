package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/middleware"
	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	builtinplugins "github.com/QuantumNous/new-api/plugins"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDoubaoAudioNativeAliases(t *testing.T) {
	paths := []string{"/api/v3/contents/generations", "/doubao/api/v3/contents/generations"}
	engine := gin.New()
	SetApiRouter(engine)
	SetTaskPluginProtocolRouter(engine)
	for _, path := range paths {
		res := httptest.NewRecorder()
		engine.ServeHTTP(res, httptest.NewRequest(http.MethodPost, path, nil))
		require.Equal(t, http.StatusUnauthorized, res.Code, path)
	}
	previous := pluginruntime.DefaultRegistry
	pluginruntime.DefaultRegistry = pluginruntime.NewRegistry()
	t.Cleanup(func() { pluginruntime.DefaultRegistry = previous })
	source, err := builtinplugins.Source("doubao")
	require.NoError(t, err)
	_, err = pluginruntime.DefaultRegistry.RegisterFactory(source, pluginruntime.Options{Key: "doubao"})
	require.NoError(t, err)
	engine = gin.New()
	for _, path := range paths {
		engine.POST(path, pinDeclaredTaskPluginRoute(http.MethodPost, doubaoAudioPath), middleware.PrepareTaskPluginRoute(), func(c *gin.Context) {
			require.Equal(t, "doubao", c.GetString("expected_task_plugin_key"))
			require.Equal(t, "text_to_audio", c.GetString("task_action"))
			c.Status(http.StatusNoContent)
		})
		for _, tc := range []struct {
			model string
			code  int
		}{{"doubao-seed-audio-1.5", 204}, {"doubao-seedance-2.0", 400}} {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"model":"`+tc.model+`","content":[{"type":"text","text":"waves"}]}`))
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			engine.ServeHTTP(res, req)
			require.Equal(t, tc.code, res.Code, res.Body.String())
		}
	}
}
