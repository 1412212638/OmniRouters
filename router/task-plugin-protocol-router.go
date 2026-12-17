package router

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/gin-gonic/gin"
)

func SetTaskPluginProtocolRouter(router *gin.Engine) {
	// Resolve the declaration on every request so marketplace installation and
	// activation take effect without restarting the HTTP server.
	router.POST("/v1/systemone",
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinTypeSafeRoute, middleware.ModelRequestRateLimit(), middleware.PrepareTaskPluginRoute(),
		middleware.Distribute(), controller.RelayTask,
	)
	for _, protocol := range pluginruntime.HostProtocols() {
		for _, operation := range protocol.Operations {
			for _, method := range operation.Methods {
				handlers, err := taskPluginProtocolHandlers(protocol.Name, operation.Name)
				if err != nil {
					panic(err)
				}
				router.Handle(method, operation.Path, handlers...)
			}
		}
	}
	registerDoubaoNativeRoutes(router)
	registerHailuoNativeRoutes(router)
	registerMagiNativeRoutes(router)
	registerViduNativeRoutes(router)
}

func registerViduNativeRoutes(router *gin.Engine) {
	vidu := router.Group("/ent/v2", middleware.RouteTag("relay"), func(c *gin.Context) {
		// Accept Vidu's Token scheme only on these routes. TokenAuth still
		// validates the gateway key and applies the usual access controls.
		scheme, key, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if ok && strings.EqualFold(scheme, "Token") {
			c.Request.Header.Set("Authorization", "Bearer "+strings.TrimSpace(key))
		}
	}, middleware.TokenAuth(), middleware.SystemPerformanceCheck())
	for _, path := range []string{"/text2video", "/img2video", "/start-end2video", "/reference2video"} {
		vidu.POST(path, pinDeclaredTaskPluginRoute(http.MethodPost, vidu.BasePath()+path),
			middleware.ModelRequestRateLimit(), middleware.PrepareTaskPluginRoute(), middleware.Distribute(), controller.RelayTask)
	}
	const query = "/tasks/:task_id/creations"
	vidu.GET(query, pinDeclaredTaskPluginRoute(http.MethodGet, vidu.BasePath()+query), middleware.PrepareTaskPluginRoute())
}

func registerMagiNativeRoutes(router *gin.Engine) {
	for _, path := range []string{"/v2/generations", "/compatible/ark/api/v3/contents/generations/tasks"} {
		declared := "/miga" + path
		for _, prefix := range []string{"/miga", ""} {
			router.POST(prefix+path,
				middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
				pinDeclaredTaskPluginRoute(http.MethodPost, declared), middleware.ModelRequestRateLimit(),
				middleware.PrepareTaskPluginRoute(), middleware.Distribute(), controller.RelayTask,
			)
			router.GET(prefix+path+"/:task_id",
				middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
				pinDeclaredTaskPluginRoute(http.MethodGet, declared+"/:task_id"), middleware.PrepareTaskPluginRoute(),
			)
		}
	}
}

func registerHailuoNativeRoutes(router *gin.Engine) {
	const createPath = "/v2/video_generation"
	const queryPath = "/v2/query/video_generation/:task_id"
	router.POST(createPath,
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinDeclaredTaskPluginRoute(http.MethodPost, createPath), middleware.ModelRequestRateLimit(),
		middleware.PrepareTaskPluginRoute(), middleware.Distribute(), controller.RelayTask,
	)
	router.GET(queryPath,
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinDeclaredTaskPluginRoute(http.MethodGet, queryPath), middleware.PrepareTaskPluginRoute(),
	)
}

func registerSunoNativeRoutes(router *gin.RouterGroup) {
	const submitPath = "/suno/submit/:action"
	const batchQueryPath = "/suno/fetch"
	const queryPath = "/suno/fetch/:task_id"

	router.POST("/submit/:action",
		pinDeclaredTaskPluginRoute(http.MethodPost, submitPath),
		middleware.PrepareTaskPluginRoute(), middleware.ModelRequestRateLimit(),
		middleware.Distribute(), controller.RelayTask,
	)
	router.POST("/fetch",
		pinDeclaredTaskPluginRoute(http.MethodPost, batchQueryPath), middleware.PrepareTaskPluginRoute(),
	)
	router.GET("/fetch/:task_id",
		pinDeclaredTaskPluginRoute(http.MethodGet, queryPath), middleware.PrepareTaskPluginRoute(),
	)
}

func astraFlowNativeSubmitHandlers(declaredPath string) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinDeclaredTaskPluginRoute(http.MethodPost, declaredPath), middleware.ModelRequestRateLimit(),
		middleware.PrepareTaskPluginRoute(), middleware.Distribute(), controller.RelayTask,
	}
}

func astraFlowNativeQueryHandlers(declaredPath string) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinDeclaredTaskPluginRoute(http.MethodGet, declaredPath), middleware.PrepareTaskPluginRoute(),
	}
}

func isAstraFlowInteraction(c *gin.Context) bool {
	return c.Request.Method == http.MethodPost && c.Request.URL.Path == "/v1beta/models/interactions"
}

func prepareAstraFlowInteraction(c *gin.Context) {
	if !isAstraFlowInteraction(c) {
		return
	}
	pinDeclaredTaskPluginRoute(http.MethodPost, "/v1beta/models/interactions")(c)
	if !c.IsAborted() {
		middleware.PrepareTaskPluginRoute()(c)
	}
}

const doubaoAudioPath = "/doubao/api/v3/contents/generations"

// registerDoubaoNativeRoutes keeps the historical /doubao-prefixed Ark task
// API available alongside the official /api/v3 aliases registered in the API
// router. Both paths enter the same task-plugin pipeline and are pinned to the
// currently loaded plugin generation on every request.
func registerDoubaoNativeRoutes(router *gin.Engine) {
	const (
		createPath = "/doubao/api/v3/contents/generations/tasks"
		queryPath  = "/doubao/api/v3/contents/generations/tasks/:task_id"
	)
	router.POST(doubaoAudioPath, doubaoNativeSubmitHandlers(http.MethodPost, doubaoAudioPath)...)
	router.POST(createPath, doubaoNativeSubmitHandlers(http.MethodPost, createPath)...)
	router.GET(queryPath, doubaoNativeQueryHandlers(http.MethodGet, queryPath)...)
}

func doubaoNativeSubmitHandlers(method, declaredPath string) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinDeclaredTaskPluginRoute(method, declaredPath), middleware.ModelRequestRateLimit(),
		middleware.PrepareTaskPluginRoute(), middleware.Distribute(), controller.RelayTask,
	}
}

func doubaoNativeQueryHandlers(method, declaredPath string) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
		pinDeclaredTaskPluginRoute(method, declaredPath), middleware.PrepareTaskPluginRoute(),
	}
}

func pinDeclaredTaskPluginRoute(method, declaredPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		generation := pluginruntime.DefaultRegistry.Generation()
		binding, ok := generation.LookupDeclaredRoute(method, declaredPath)
		if !ok || binding.Plugin == nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": gin.H{
				"message": "Native task route is unavailable; install and enable its task plugin",
				"type":    "new_api_error", "code": "task_plugin_route_unavailable",
			}})
			return
		}
		c.Set(pluginruntime.ContextKeyPinnedRoute, pluginruntime.PinnedRoute{
			Generation: generation, Plugin: binding.Plugin, Route: binding.Route,
		})
	}
}

func pinTypeSafeRoute(c *gin.Context) {
	generation := pluginruntime.DefaultRegistry.Generation()
	binding, ok := generation.LookupDeclaredRoute(http.MethodPost, "/typesafe/v1/systemone")
	if !ok || binding.Plugin == nil || binding.Plugin.Meta.Key != "typesafe" {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": gin.H{
			"message": "TypeSafe native route is unavailable; install and enable the TypeSafe plugin",
			"type":    "new_api_error", "code": "task_plugin_route_unavailable",
		}})
		return
	}
	c.Set(pluginruntime.ContextKeyPinnedRoute, pluginruntime.PinnedRoute{
		Generation: generation, Plugin: binding.Plugin, Route: binding.Route,
	})
}

func taskPluginProtocolHandlers(protocol, operation string) ([]gin.HandlerFunc, error) {
	switch protocol + "." + operation {
	case "openai_responses.create":
		return []gin.HandlerFunc{
			middleware.RouteTag("relay"), middleware.SystemPerformanceCheck(), middleware.TokenAuth(),
			middleware.ModelRequestRateLimit(), middleware.PrepareResponseOperation, middleware.RouteTaskPluginEndpoint(), middleware.PrepareTaskPluginEndpoint(), middleware.Distribute(),
			func(c *gin.Context) {
				controller.RelayTaskPluginEndpoint(c, func(c *gin.Context) { controller.Relay(c, types.RelayFormatOpenAIResponses) })
			},
		}, nil
	case "openai_image.generate", "openai_image.edit":
		return []gin.HandlerFunc{
			middleware.RouteTag("relay"), middleware.SystemPerformanceCheck(), middleware.TokenAuth(),
			middleware.ModelRequestRateLimit(), middleware.RouteTaskPluginEndpoint(), middleware.PrepareTaskPluginEndpoint(), middleware.Distribute(),
			func(c *gin.Context) {
				controller.RelayTaskPluginEndpoint(c, func(c *gin.Context) { controller.Relay(c, types.RelayFormatOpenAIImage) })
			},
		}, nil
	case pluginruntime.ProtocolOpenAIAudio + ".create":
		return []gin.HandlerFunc{
			middleware.RouteTag("relay"), middleware.SystemPerformanceCheck(), middleware.TokenAuth(),
			middleware.ModelRequestRateLimit(), middleware.RouteTaskPluginEndpoint(), middleware.PrepareTaskPluginEndpoint(), middleware.Distribute(),
			func(c *gin.Context) {
				controller.RelayTaskPluginEndpoint(c, func(c *gin.Context) { controller.Relay(c, types.RelayFormatOpenAIAudio) })
			},
		}, nil
	case pluginruntime.ProtocolMiniMaxT2A + ".create":
		return []gin.HandlerFunc{
			middleware.RouteTag("relay"), middleware.SystemPerformanceCheck(), middleware.TokenAuth(),
			middleware.ModelRequestRateLimit(), middleware.RouteTaskPluginEndpoint(), middleware.PrepareTaskPluginEndpoint(), middleware.Distribute(),
			func(c *gin.Context) {
				controller.RelayTaskPluginEndpoint(c, func(c *gin.Context) {
					c.JSON(http.StatusNotFound, gin.H{"error": gin.H{
						"message": "MiniMax native speech task plugin is unavailable for this model",
						"type":    "invalid_request_error",
						"code":    "task_plugin_route_unavailable",
					}})
				})
			},
		}, nil
	case "openai_video.create":
		return []gin.HandlerFunc{
			middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.SystemPerformanceCheck(),
			middleware.RouteTaskPluginEndpoint(), middleware.TaskPluginEndpointOnly(middleware.ModelRequestRateLimit()), middleware.PrepareTaskPluginEndpoint(), middleware.Distribute(),
			func(c *gin.Context) { controller.RelayTaskPluginEndpoint(c, controller.RelayTask) },
		}, nil
	case "openai_responses.retrieve":
		return []gin.HandlerFunc{middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.ModelRequestRateLimit(), controller.StoredResponseOperation}, nil
	case "openai_video.retrieve":
		return []gin.HandlerFunc{middleware.RouteTag("relay"), middleware.TokenAuth(), middleware.Distribute(), controller.RelayTaskFetch}, nil
	case "openai_video.content":
		return []gin.HandlerFunc{middleware.RouteTag("relay"), middleware.TokenAuth(), controller.VideoProxy}, nil
	default:
		return nil, fmt.Errorf("host protocol registry operation %s.%s has no handler", protocol, operation)
	}
}
