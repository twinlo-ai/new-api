package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestTwinloDocsToMarkdownFromThePage(t *testing.T) {
	page, err := os.ReadFile("../web/public/docs/index.html")
	require.NoError(t, err)
	markdown, err := twinloDocsToMarkdown(page)
	require.NoError(t, err)

	for _, want := range []string{
		"# Twinlo API documentation",
		"## Video generation (Seedance)",
		"POST `/api/v3/contents/generations/tasks`",
		"```bash\ncurl " + twinloDocsBase + "/api/v3/contents/generations/tasks",
		"| HTTP status | Meaning | What to do |",
		"| Video | Yes | **No**, URL only |",
		"> **URLs** must be downloadable",
	} {
		require.Contains(t, markdown.en, want)
	}
	require.Contains(t, markdown.zh, "## 视频生成（Seedance）")
	require.NotContains(t, markdown.en, "视频生成")
	require.NotContains(t, markdown.en, "<")
}

func TestTwinloDocsRoutesNameTheSite(t *testing.T) {
	page, err := os.ReadFile("../web/public/docs/index.html")
	require.NoError(t, err)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	require.NoError(t, setTwinloDocsRoutes(router, page, func(c *gin.Context) {}))

	for _, path := range []string{"/llms.txt", "/llms-full.txt", "/llms-full.zh.txt"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "http://api.example.com"+path, nil)
		request.Header.Set("X-Forwarded-Proto", "https")
		router.ServeHTTP(recorder, request)
		require.Equal(t, http.StatusOK, recorder.Code, path)
		body := recorder.Body.String()
		require.False(t, strings.Contains(body, twinloDocsBase), path)
		require.Contains(t, body, "https://api.example.com", path)
	}
}
