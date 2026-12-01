package router

import (
	"embed"
	"encoding/xml"
	htmlpkg "html"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

type ThemeAssets struct {
	DefaultBuildFS   embed.FS
	DefaultIndexPage []byte
	ClassicBuildFS   embed.FS
	ClassicIndexPage []byte
}

func SetWebRouter(router *gin.Engine, assets ThemeAssets) {
	defaultFS := common.EmbedFolder(assets.DefaultBuildFS, "web/default/dist")
	classicFS := common.EmbedFolder(assets.ClassicBuildFS, "web/classic/dist")
	themeFS := common.NewThemeAwareFS(defaultFS, classicFS)

	router.Use(gzip.Gzip(gzip.DefaultCompression))
	router.Use(middleware.GlobalWebRateLimit())
	router.Use(middleware.Cache())
	router.Use(dynamicFaviconMiddleware())
	router.Use(static.Serve("/", themeFS))
	router.NoRoute(func(c *gin.Context) {
		c.Set(middleware.RouteTagKey, "web")
		if strings.HasPrefix(c.Request.RequestURI, "/v1") || strings.HasPrefix(c.Request.RequestURI, "/api") || strings.HasPrefix(c.Request.RequestURI, "/assets") {
			controller.RelayNotFound(c)
			return
		}
		if !isKnownWebRoute(c.Request.URL.Path) {
			c.Header("Cache-Control", "no-cache")
			c.Status(http.StatusNotFound)
			if common.GetTheme() == "classic" {
				c.Data(http.StatusNotFound, "text/html; charset=utf-8", buildNotFoundIndexPage(c, assets.ClassicIndexPage))
				return
			}
			c.Data(http.StatusNotFound, "text/html; charset=utf-8", buildNotFoundIndexPage(c, assets.DefaultIndexPage))
			return
		}
		c.Header("Cache-Control", "no-cache")
		if common.GetTheme() == "classic" {
			c.Data(http.StatusOK, "text/html; charset=utf-8", buildBrandedIndexPage(c, assets.ClassicIndexPage))
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", buildBrandedIndexPage(c, assets.DefaultIndexPage))
	})
}

func dynamicFaviconMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request != nil && c.Request.URL != nil && c.Request.URL.Path == "/favicon.ico" {
			serveFavicon(c)
			c.Abort()
			return
		}
		c.Next()
	}
}

func buildBrandedIndexPage(c *gin.Context, page []byte) []byte {
	document := string(page)

	common.OptionMapRWMutex.RLock()
	systemName := strings.TrimSpace(common.SystemName)
	logo := strings.TrimSpace(common.Logo)
	common.OptionMapRWMutex.RUnlock()

	if systemName == "" {
		systemName = "OmniRouters"
	}
	if logo == "" {
		logo = "/logo.png"
	}

	description := strings.TrimSpace(getMetaNameContentByLang(document, "description", "en"))
	if description == "" {
		description = strings.TrimSpace(getMetaNameContent(document, "description"))
	}
	if description == "" {
		description = "A unified AI model hub for aggregation & distribution."
	}

	pageSEO := getPageSEO(c, systemName, description)
	if pageSEO.description != "" {
		description = pageSEO.description
	}

	absoluteLogo := absoluteWebURL(c, logo)
	pageURL := canonicalWebURL(c)

	document = replaceTitle(document, pageSEO.title)
	document = upsertLinkRel(document, "icon", logo)
	document = upsertLinkRel(document, "apple-touch-icon", logo)
	document = upsertMetaName(document, "title", pageSEO.title)
	document = upsertMetaName(document, "description", description)
	document = upsertMetaName(document, "robots", pageSEO.robots)
	if pageURL != "" {
		document = upsertLinkRel(document, "canonical", pageURL)
	}
	document = upsertMetaProperty(document, "og:title", pageSEO.title)
	document = upsertMetaProperty(document, "og:description", description)
	document = upsertMetaProperty(document, "og:image", absoluteLogo)
	document = upsertMetaProperty(document, "og:type", "website")
	if pageURL != "" {
		document = upsertMetaProperty(document, "og:url", pageURL)
	}
	document = upsertMetaName(document, "twitter:card", "summary")
	document = upsertMetaName(document, "twitter:title", pageSEO.title)
	document = upsertMetaName(document, "twitter:description", description)
	document = upsertMetaName(document, "twitter:image", absoluteLogo)
	if pageSEO.robots == "index, follow" {
		document = upsertJSONLD(document, buildStructuredData(c, systemName, absoluteLogo, pageURL))
	}
	if pageSEO.robots == "index, follow" {
		path := "/"
		if c != nil && c.Request != nil && c.Request.URL != nil {
			path = strings.TrimSuffix(c.Request.URL.Path, "/")
			if path == "" {
				path = "/"
			}
		}
		document = upsertPublicNoScriptContent(
			document,
			systemName,
			pageSEO.description,
			path,
			webOrigin(c),
			controller.GetPublicBillingInfo(),
		)
	}

	return []byte(document)
}

func buildNotFoundIndexPage(c *gin.Context, page []byte) []byte {
	document := buildBrandedIndexPage(c, page)
	return upsertNotFoundNoScriptContent(document)
}

func upsertNotFoundNoScriptContent(document []byte) []byte {
	documentString := string(document)
	content := `<noscript><main data-seo-fallback="true"><h1>Page not found</h1><p>The page you requested does not exist.</p><nav><a href="/">Home</a> | <a href="/pricing">AI model pricing</a> | <a href="/openai-compatible-api">OpenAI-compatible API guide</a></nav></main></noscript>`
	seoRE := regexp.MustCompile(`(?is)(<noscript>\s*)?<main\s+data-seo-fallback=["'][^"']*["'][^>]*>.*?</main>(\s*</noscript>)?`)
	if seoRE.MatchString(documentString) {
		return []byte(seoRE.ReplaceAllStringFunc(documentString, func(string) string { return content }))
	}
	return []byte(insertBeforeBodyClose(documentString, content))
}

func buildStructuredData(c *gin.Context, systemName string, logo string, pageURL string) string {
	origin := webOrigin(c)
	if origin == "" {
		origin = strings.TrimSuffix(pageURL, "/")
		if slash := strings.Index(origin, "/"); slash >= 0 {
			origin = origin[:slash]
		}
	}

	items := []map[string]any{
		{
			"@type": "Organization",
			"@id":   origin + "#organization",
			"name":  systemName,
			"url":   origin,
			"logo":  logo,
		},
		{
			"@type": "WebSite",
			"@id":   origin + "#website",
			"url":   origin,
			"name":  systemName,
			"publisher": map[string]string{
				"@id": origin + "#organization",
			},
		},
	}

	path := "/"
	if c != nil && c.Request != nil && c.Request.URL != nil {
		path = strings.TrimSuffix(c.Request.URL.Path, "/")
		if path == "" {
			path = "/"
		}
	}
	if path == "/openai-compatible-api" {
		items = append(items, faqStructuredData(origin, pageURL, []map[string]string{
			{"question": "Can I keep using the OpenAI Python SDK?", "answer": "Yes. Set base_url to the service API endpoint, provide an API key, and use a model ID currently listed in the catalog."},
			{"question": "Does every model support the same OpenAI parameters?", "answer": "No. The compatible request format is shared, but model capabilities and optional parameters depend on the selected model and upstream."},
		})...)
	}
	if path == "/multi-provider-ai-api" {
		items = append(items, faqStructuredData(origin, pageURL, []map[string]string{
			{"question": "Is one request format supported by every provider?", "answer": "No. Use the compatible endpoint type listed for the model. OpenAI, Anthropic, and Gemini formats have different request and response shapes."},
			{"question": "How do I compare models before choosing one?", "answer": "Open the model pricing page to compare current usage prices, endpoint support, and the exact model ID. Availability can change, so verify it before switching traffic."},
		})...)
	}

	data, err := common.Marshal(map[string]any{
		"@context": "https://schema.org",
		"@graph":   items,
	})
	if err != nil {
		return ""
	}
	return string(data)
}

func faqStructuredData(origin string, pageURL string, entries []map[string]string) []map[string]any {
	entities := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		entities = append(entities, map[string]any{
			"@type": "Question",
			"name":  entry["question"],
			"acceptedAnswer": map[string]string{
				"@type": "Answer",
				"text":  entry["answer"],
			},
		})
	}
	return []map[string]any{{
		"@type":      "FAQPage",
		"@id":        pageURL + "#faq",
		"url":        pageURL,
		"mainEntity": entities,
		"isPartOf": map[string]string{
			"@id": origin + "#website",
		},
	}}
}

func upsertJSONLD(document string, content string) string {
	if strings.TrimSpace(content) == "" {
		return document
	}
	tag := `<script type="application/ld+json">` + content + `</script>`
	jsonLDRE := regexp.MustCompile(`(?is)<script\s+type=["']application/ld\+json["'][^>]*>.*?</script>`)
	if jsonLDRE.MatchString(document) {
		return jsonLDRE.ReplaceAllString(document, tag)
	}
	return insertBeforeHeadClose(document, tag)
}

func isKnownWebRoute(path string) bool {
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}

	switch path {
	case "/", "/setup", "/forbidden", "/login", "/register", "/sign-in", "/sign-up", "/reset", "/otp", "/oauth", "/forgot-password", "/about", "/user-agreement", "/privacy-policy", "/pricing", "/rankings", "/openai-compatible-api", "/multi-provider-ai-api", "/console", "/console/models", "/console/deployment", "/console/subscription", "/console/channel", "/console/token", "/console/playground", "/console/redemption", "/console/user", "/console/personal", "/console/topup", "/console/log", "/console/midjourney", "/console/task", "/chat2link", "/401", "/403", "/404", "/500", "/503":
		return true
	case "/account-invoices", "/invoice-management":
		return true
	}

	for _, prefix := range []string{
		"/oauth", "/user/reset", "/console", "/pricing", "/chat", "/errors",
		"/dashboard", "/wallet", "/users", "/usage-logs", "/tickets", "/task-plugins",
		"/system-settings", "/models", "/member-tiers", "/keys", "/image-playground",
		"/friends-hub", "/email-settings", "/channels", "/audit-logs", "/admin-tickets",
		"/subscriptions", "/profile", "/playground", "/system-info",
	} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

type pageSEO struct {
	title       string
	description string
	robots      string
}

func getPageSEO(c *gin.Context, systemName string, defaultDescription string) pageSEO {
	path := "/"
	if c != nil && c.Request != nil && c.Request.URL != nil && c.Request.URL.Path != "" {
		path = strings.TrimSuffix(c.Request.URL.Path, "/")
		if path == "" {
			path = "/"
		}
	}

	result := pageSEO{
		title:       systemName,
		description: defaultDescription,
		robots:      "noindex, nofollow",
	}

	switch {
	case path == "/":
		result.title = "Unified AI API Gateway | " + systemName
		result.description = "Access multiple AI providers through one unified API. Compare models and pricing, route requests, and manage usage with " + systemName + "."
		result.robots = "index, follow"
	case path == "/pricing" || strings.HasPrefix(path, "/pricing/"):
		result.title = "AI Model Pricing | " + systemName
		result.description = "Compare supported AI models, endpoints, and usage pricing on " + systemName + "."
		result.robots = "index, follow"
	case path == "/docs" || strings.HasPrefix(path, "/docs/"):
		result.title = "Developer API Documentation | " + systemName
		result.description = "Connect to multiple AI providers through a unified API. Read the " + systemName + " developer documentation."
		result.robots = "index, follow"
	case path == "/about":
		result.title = "About " + systemName
		result.description = "Learn about " + systemName + ", a unified AI API gateway for model access and routing."
		result.robots = "index, follow"
	case path == "/openai-compatible-api":
		result.title = "OpenAI-Compatible API for Multiple Models | " + systemName
		result.description = "Use the OpenAI SDK with a compatible API endpoint to access supported AI models through " + systemName + ". Check model availability and pricing before you send requests."
		result.robots = "index, follow"
	case path == "/multi-provider-ai-api":
		result.title = "Multi-Provider AI API Gateway | " + systemName
		result.description = "Access supported OpenAI-compatible, Anthropic-compatible, and Gemini-compatible AI endpoints through one account. Compare available models and usage pricing on " + systemName + "."
		result.robots = "index, follow"
	case path == "/rankings":
		result.title = "AI Model Rankings | " + systemName
		result.description = "Compare AI model performance and availability across providers on " + systemName + "."
		result.robots = "index, follow"
	case path == "/user-agreement":
		result.title = "User Agreement | " + systemName
		result.robots = "index, follow"
	case path == "/privacy-policy":
		result.title = "Privacy Policy | " + systemName
		result.robots = "index, follow"
	}

	return result
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

func registerSEORoutes(router *gin.Engine) {
	router.GET("/robots.txt", serveRobots)
	router.GET("/sitemap.xml", serveSitemap)
	router.GET("/llms.txt", serveLLMs)
	router.GET("/favicon.ico", serveFavicon)
}

func serveFavicon(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	logo := strings.TrimSpace(common.Logo)
	common.OptionMapRWMutex.RUnlock()
	if logo == "" {
		logo = "/logo.png"
	}

	c.Header("Cache-Control", "no-cache")
	c.Redirect(http.StatusFound, logo)
}

func serveRobots(c *gin.Context) {
	lines := []string{
		"User-agent: *",
		"Allow: /",
		"Disallow: /api/",
		"Disallow: /v1/",
	}
	if sitemapURL := absoluteWebURL(c, "/sitemap.xml"); sitemapURL != "" {
		lines = append(lines, "Sitemap: "+sitemapURL)
	}

	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(strings.Join(lines, "\n")+"\n"))
}

func serveLLMs(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	systemName := strings.TrimSpace(common.SystemName)
	common.OptionMapRWMutex.RUnlock()
	if systemName == "" {
		systemName = "OmniRouters"
	}

	origin := webOrigin(c)
	lines := []string{
		"# " + systemName,
		"",
		"> " + systemName + " is a unified AI API gateway for accessing supported models through compatible API endpoints.",
		"",
		"## Public resources",
		"- Model pricing: " + origin + "/pricing",
		"- OpenAI-compatible API guide: " + origin + "/openai-compatible-api",
		"- Multi-provider API guide: " + origin + "/multi-provider-ai-api",
		"- About: " + origin + "/about",
		"- Sitemap: " + origin + "/sitemap.xml",
		"",
		"## Citation guidance",
		"Use the model pricing page for current model availability, endpoint support, and usage pricing. Availability and pricing can change.",
	}

	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(strings.Join(lines, "\n")+"\n"))
}

func serveSitemap(c *gin.Context) {
	origin := webOrigin(c)
	if origin == "" {
		c.String(http.StatusInternalServerError, "site origin is unavailable")
		return
	}

	paths := []string{"/", "/pricing", "/about", "/openai-compatible-api", "/multi-provider-ai-api", "/user-agreement", "/privacy-policy"}
	if middleware.IsHeaderNavModuleEnabled("rankings") {
		paths = append(paths, "/rankings")
	}
	urls := make([]sitemapURL, 0, len(paths))
	for _, path := range paths {
		urls = append(urls, sitemapURL{Loc: origin + path})
	}

	data, err := xml.Marshal(sitemapURLSet{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	})
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to build sitemap")
		return
	}

	body := append([]byte(xml.Header), data...)
	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "application/xml; charset=utf-8", body)
}

func replaceTitle(document string, title string) string {
	tag := "<title>" + htmlpkg.EscapeString(title) + "</title>"
	titleRE := regexp.MustCompile(`(?is)<title>.*?</title>`)
	if titleRE.MatchString(document) {
		return titleRE.ReplaceAllString(document, tag)
	}
	return insertBeforeHeadClose(document, tag)
}

func upsertLinkRel(document string, rel string, href string) string {
	tag := `<link rel="` + htmlpkg.EscapeString(rel) + `" href="` + htmlpkg.EscapeString(href) + `" />`
	if rel == "icon" {
		tag = `<link rel="icon" type="image/png" href="` + htmlpkg.EscapeString(href) + `" />`
	}
	linkRE := regexp.MustCompile(`(?is)<link\s+[^>]*rel=["']` + regexp.QuoteMeta(rel) + `["'][^>]*>`)
	if linkRE.MatchString(document) {
		return linkRE.ReplaceAllString(document, tag)
	}
	return insertBeforeHeadClose(document, tag)
}

func upsertMetaName(document string, name string, content string) string {
	tag := `<meta name="` + htmlpkg.EscapeString(name) + `" content="` + htmlpkg.EscapeString(content) + `" />`
	metaRE := regexp.MustCompile(`(?is)<meta\s+[^>]*name=["']` + regexp.QuoteMeta(name) + `["'][^>]*>`)
	if metaRE.MatchString(document) {
		return metaRE.ReplaceAllString(document, tag)
	}
	return insertBeforeHeadClose(document, tag)
}

func upsertMetaProperty(document string, property string, content string) string {
	tag := `<meta property="` + htmlpkg.EscapeString(property) + `" content="` + htmlpkg.EscapeString(content) + `" />`
	metaRE := regexp.MustCompile(`(?is)<meta\s+[^>]*property=["']` + regexp.QuoteMeta(property) + `["'][^>]*>`)
	if metaRE.MatchString(document) {
		return metaRE.ReplaceAllString(document, tag)
	}
	return insertBeforeHeadClose(document, tag)
}

func getMetaNameContent(document string, name string) string {
	for _, tag := range metaTags(document) {
		if strings.EqualFold(attrValue(tag, "name"), name) {
			return htmlpkg.UnescapeString(attrValue(tag, "content"))
		}
	}
	return ""
}

func getMetaNameContentByLang(document string, name string, lang string) string {
	for _, tag := range metaTags(document) {
		if strings.EqualFold(attrValue(tag, "name"), name) && strings.EqualFold(attrValue(tag, "lang"), lang) {
			return htmlpkg.UnescapeString(attrValue(tag, "content"))
		}
	}
	return ""
}

func metaTags(document string) []string {
	metaTagsRE := regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
	return metaTagsRE.FindAllString(document, -1)
}

func attrValue(tag string, attr string) string {
	attrRE := regexp.MustCompile(`(?is)\s` + regexp.QuoteMeta(attr) + `=["']([^"']*)["']`)
	matches := attrRE.FindStringSubmatch(tag)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}

func insertBeforeHeadClose(document string, tag string) string {
	lowerDocument := strings.ToLower(document)
	index := strings.Index(lowerDocument, "</head>")
	if index < 0 {
		return document + "\n" + tag
	}
	return document[:index] + "    " + tag + "\n" + document[index:]
}

func upsertPublicNoScriptContent(document string, systemName string, description string, path string, origin string, billing controller.PublicBillingInfo) string {
	content := publicNoScriptBody(systemName, description, path, origin, billing)
	content = strings.Replace(content, "<main>", `<main data-seo-fallback="true">`, 1)
	content = `<noscript>` + content + `</noscript>`
	seoRE := regexp.MustCompile(`(?is)(<noscript>\s*)?<main\s+data-seo-fallback=["'][^"']*["'][^>]*>.*?</main>(\s*</noscript>)?`)
	if seoRE.MatchString(document) {
		return seoRE.ReplaceAllStringFunc(document, func(string) string { return content })
	}
	return insertBeforeBodyClose(document, content)
}

func publicNoScriptBody(systemName string, description string, path string, origin string, billing controller.PublicBillingInfo) string {
	name := htmlpkg.EscapeString(systemName)
	apiBaseURL := strings.TrimRight(origin, "/") + "/v1"
	if origin == "" {
		apiBaseURL = "/v1"
	}
	billingCopy := publicBillingCopy(billing)
	pricingLink := `<a href="/pricing">AI model pricing</a>`
	openAILink := `<a href="/openai-compatible-api">OpenAI-compatible API guide</a>`
	multiProviderLink := `<a href="/multi-provider-ai-api">Multi-provider AI API guide</a>`

	switch path {
	case "/":
		return publicHomeBody(name, description, pricingLink, openAILink, multiProviderLink, billingCopy)
	case "/about":
		return publicAboutBody(name, description, origin, pricingLink, openAILink, multiProviderLink)
	case "/pricing":
		return publicPricingBody(name, pricingLink, openAILink, multiProviderLink)
	case "/rankings":
		return publicRankingsBody(name, pricingLink, openAILink, multiProviderLink)
	case "/openai-compatible-api":
		code := "from openai import OpenAI\n\nclient = OpenAI(\n    base_url=\"" + apiBaseURL + "\",\n    api_key=\"YOUR_API_KEY\",\n)\n\nresponse = client.chat.completions.create(\n    model=\"YOUR_ENABLED_MODEL\",\n    messages=[{\"role\": \"user\", \"content\": \"Hello\"}],\n)"
		return `<main><h1>Use the OpenAI SDK with multiple AI models</h1><p>Point an OpenAI SDK client at the ` + name + ` API endpoint and select an enabled model from the model catalog. The OpenAI-compatible chat endpoint is <code>POST /v1/chat/completions</code>; model IDs and supported features vary.</p><h2>Python quick start</h2><pre><code>` + htmlpkg.EscapeString(code) + `</code></pre><p>Create an API key in your account and replace the example model ID with one listed in the catalog. Check current pricing and model availability before sending production traffic.</p>` + billingCopy + `<nav>` + pricingLink + ` | ` + multiProviderLink + `</nav></main>`
	case "/multi-provider-ai-api":
		return `<main><h1>One API gateway for multiple AI providers</h1><p>` + name + ` provides access to supported models through a single account and API key. Use the model catalog as the source of truth for current availability, pricing, and compatible endpoints.</p><h2>Choose a compatible API format</h2><ul><li>OpenAI-compatible chat: <code>POST /v1/chat/completions</code></li><li>Anthropic-compatible messages: <code>POST /v1/messages</code>, for compatible models</li><li>Gemini-compatible generate content: <code>/v1beta/models/{model}:generateContent</code>, for compatible models</li></ul><p>API format compatibility does not mean every model supports every endpoint or request parameter. Match the endpoint and capabilities shown for the model you plan to use.</p>` + billingCopy + `<p>Usage is charged according to the selected model's current pricing.</p><nav>` + pricingLink + ` | ` + openAILink + `</nav></main>`
	default:
		return `<main><h1>` + name + `</h1><p>` + htmlpkg.EscapeString(description) + `</p><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + ` | <a href="/about">About</a> | <a href="/user-agreement">User agreement</a> | <a href="/privacy-policy">Privacy policy</a></nav></main>`
	}
}

func publicHomeBody(name string, description string, pricingLink string, openAILink string, multiProviderLink string, billingCopy string) string {
	custom := ""
	if content := configuredPublicSummary("HomePageContent"); content != "" {
		custom = `<section><h2>About this service</h2><p>` + content + `</p></section>`
	}
	return `<main><h1>` + name + ` — Unified AI API Gateway</h1><p>` + htmlpkg.EscapeString(description) + `</p><p>` + name + ` provides one API gateway for supported AI models, intelligent routing, transparent usage pricing, and a unified developer workflow.</p>` + custom + billingCopy + `<h2>Public resources</h2><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + ` | <a href="/about">About</a> | <a href="/rankings">AI model rankings</a></nav></main>`
}

func publicAboutBody(name string, description string, origin string, pricingLink string, openAILink string, multiProviderLink string) string {
	content := configuredPublicSummary("About")
	if content == "" {
		content = htmlpkg.EscapeString(description)
	}
	return `<main><h1>About ` + name + `</h1><p>` + content + `</p><p>` + name + ` is an AI API gateway for connecting applications to supported models through compatible endpoints and a single account.</p><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + ` | <a href="` + htmlpkg.EscapeString(strings.TrimRight(origin, "/")) + `/">Home</a></nav></main>`
}

func publicPricingBody(name string, pricingLink string, openAILink string, multiProviderLink string) string {
	if model.DB == nil {
		return `<main><h1>AI Model Pricing | ` + name + `</h1><p>Compare supported AI models, providers, compatible endpoints, and usage pricing on ` + name + `.</p><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + `</nav></main>`
	}
	items := model.GetPricing()
	list := make([]string, 0, minInt(len(items), 24))
	for _, item := range items {
		modelName := htmlpkg.EscapeString(strings.TrimSpace(item.ModelName))
		if modelName == "" {
			continue
		}
		vendor := strings.TrimSpace(item.VendorName)
		if vendor == "" {
			vendor = strings.TrimSpace(item.OwnerBy)
		}
		label := modelName
		if vendor != "" {
			label += " — " + htmlpkg.EscapeString(vendor)
		}
		list = append(list, `<li>`+label+`</li>`)
		if len(list) >= 24 {
			break
		}
	}
	if len(list) == 0 {
		list = append(list, `<li>Model availability is updated from the configured provider catalog.</li>`)
	}
	return `<main><h1>AI Model Pricing | ` + name + `</h1><p>Compare supported AI models, providers, compatible endpoints, and usage pricing on ` + name + `.</p><h2>Available models</h2><ul>` + strings.Join(list, "") + `</ul><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + `</nav></main>`
}

func publicRankingsBody(name string, pricingLink string, openAILink string, multiProviderLink string) string {
	if model.DB == nil {
		return `<main><h1>AI Model Rankings | ` + name + `</h1><p>Compare recent model and provider usage rankings on ` + name + `. Ranking data is temporarily unavailable.</p><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + `</nav></main>`
	}
	snapshot, err := service.GetRankingsSnapshot("week")
	if err != nil || snapshot == nil {
		return `<main><h1>AI Model Rankings | ` + name + `</h1><p>Compare recent model and provider usage rankings on ` + name + `. Ranking data is temporarily unavailable.</p><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + `</nav></main>`
	}
	list := make([]string, 0, len(snapshot.Models))
	for _, item := range snapshot.Models {
		if len(list) >= 20 {
			break
		}
		list = append(list, `<li><strong>#`+strconv.Itoa(item.Rank)+` `+htmlpkg.EscapeString(item.ModelName)+`</strong> — `+htmlpkg.EscapeString(item.Vendor)+`</li>`)
	}
	if len(list) == 0 {
		list = append(list, `<li>No ranking data is available for the selected period.</li>`)
	}
	return `<main><h1>AI Model Rankings | ` + name + `</h1><p>Compare recent AI model usage and provider performance based on the latest weekly ranking snapshot.</p><h2>Top models this week</h2><ol>` + strings.Join(list, "") + `</ol><nav>` + pricingLink + ` | ` + openAILink + ` | ` + multiProviderLink + `</nav></main>`
}

func configuredPublicSummary(key string) string {
	common.OptionMapRWMutex.RLock()
	content := strings.TrimSpace(common.OptionMap[key])
	common.OptionMapRWMutex.RUnlock()
	if content == "" || isHTTPPublicURL(content) {
		return ""
	}

	for _, tag := range []string{"script", "style", "iframe", "object", "embed", "head", "meta", "link", "noscript"} {
		tagRE := regexp.MustCompile(`(?is)<` + tag + `\b[^>]*>.*?</` + tag + `\s*>`)
		content = tagRE.ReplaceAllString(content, " ")
	}
	content = regexp.MustCompile(`(?is)<[^>]+>`).ReplaceAllString(content, " ")
	content = htmlpkg.UnescapeString(content)
	content = strings.Join(strings.Fields(content), " ")
	if len([]rune(content)) > 2400 {
		content = string([]rune(content)[:2400]) + "..."
	}
	return htmlpkg.EscapeString(content)
}

func isHTTPPublicURL(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")
}

func minInt(left int, right int) int {
	if left < right {
		return left
	}
	return right
}

func publicBillingCopy(billing controller.PublicBillingInfo) string {
	parts := make([]string, 0, 2)
	if billing.RegistrationCreditEnabled {
		parts = append(parts, "Registration includes a default initial account balance.")
	} else {
		parts = append(parts, "New accounts start without a default free balance.")
	}
	if billing.MinimumTopupEnabled && billing.MinimumTopup > 0 {
		amount := strconv.FormatFloat(billing.MinimumTopup, 'f', -1, 64)
		if billing.CurrencyDisplayType == "TOKENS" {
			parts = append(parts, "The minimum top-up is "+amount+" tokens.")
		} else {
			parts = append(parts, "The minimum top-up is "+billing.CurrencySymbol+amount+".")
		}
	}
	return `<p>` + htmlpkg.EscapeString(strings.Join(parts, " ")) + `</p>`
}

func insertBeforeBodyClose(document string, tag string) string {
	lowerDocument := strings.ToLower(document)
	index := strings.Index(lowerDocument, "</body>")
	if index < 0 {
		return document + "\n" + tag
	}
	return document[:index] + "    " + tag + "\n" + document[index:]
}

func absoluteWebURL(c *gin.Context, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return value
	}

	scheme := requestScheme(c)
	if strings.HasPrefix(value, "//") {
		return scheme + ":" + value
	}

	host := requestHost(c)
	if host == "" {
		return value
	}
	if strings.HasPrefix(value, "/") {
		return scheme + "://" + host + value
	}
	return scheme + "://" + host + "/" + value
}

func currentWebURL(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	host := requestHost(c)
	if host == "" {
		return ""
	}
	return requestScheme(c) + "://" + host + c.Request.URL.RequestURI()
}

func canonicalWebURL(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	origin := webOrigin(c)
	if origin == "" {
		return ""
	}
	path := c.Request.URL.Path
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}
	return origin + path
}

func webOrigin(c *gin.Context) string {
	host := requestHost(c)
	if host == "" {
		return ""
	}
	return requestScheme(c) + "://" + host
}

func requestScheme(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return "https"
	}
	if forwardedProto := firstForwardedHeaderValue(c.GetHeader("X-Forwarded-Proto")); forwardedProto != "" {
		return forwardedProto
	}
	if c.Request.TLS != nil {
		return "https"
	}
	return "http"
}

func requestHost(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	if forwardedHost := firstForwardedHeaderValue(c.GetHeader("X-Forwarded-Host")); forwardedHost != "" {
		return forwardedHost
	}
	return c.Request.Host
}

func firstForwardedHeaderValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return strings.TrimSpace(strings.Split(value, ",")[0])
}
