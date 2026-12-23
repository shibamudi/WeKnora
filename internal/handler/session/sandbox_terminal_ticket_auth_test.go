package session

import (
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func newTicketMintContext(t *testing.T) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/api/v1/sessions/s1/sandbox/terminal-ticket", nil)
	return c
}

func TestSandboxTerminalBearerToken_LiveHeaderWins(t *testing.T) {
	c := newTicketMintContext(t)
	c.Request.Header.Set("Authorization", "Bearer live-jwt")
	c.Set(middleware.ContextKeyPresentedAuthorization, "Bearer stashed-jwt")

	assert.Equal(t, "live-jwt", sandboxTerminalBearerToken(c))
}

// 可信头认证会把 Authorization 从请求上剥掉并暂存到 gin context；
// ticket 铸造必须能从暂存里取回同一个 Bearer，否则可信头部署下
// 会话终端/桌面永远 401（线上 bug 的回归测试）。
func TestSandboxTerminalBearerToken_RecoversStashedBearer(t *testing.T) {
	c := newTicketMintContext(t)
	c.Set(middleware.ContextKeyPresentedAuthorization, "Bearer stashed-jwt")

	assert.Equal(t, "stashed-jwt", sandboxTerminalBearerToken(c))
}

func TestSandboxTerminalBearerToken_StashedNonBearerRejected(t *testing.T) {
	c := newTicketMintContext(t)
	c.Set(middleware.ContextKeyPresentedAuthorization, "Basic dXNlcjpwYXNz")

	assert.Empty(t, sandboxTerminalBearerToken(c))
}

func TestSandboxTerminalBearerToken_NothingPresented(t *testing.T) {
	c := newTicketMintContext(t)

	assert.Empty(t, sandboxTerminalBearerToken(c))
}
