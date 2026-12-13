// Package middleware 放「每条请求都要经过」的处理，和具体记账逻辑无关。
//
// Gin 中间件的形状是：func (c *gin.Context) { ... c.Next() ... }
// c.Next() 表示「先去执行后面的处理函数」。
// 写在 Next() 前面的代码，请求刚进来就执行；写在后面的，等业务处理完才执行。
// 所以访问日志要放在 Next() 后面，那时才知道最终状态码和花了多久。
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

const headerRequestID = "X-Request-ID"

// RequestID 给每个请求一个编号，并写回响应头。
// 出错时拿这个编号去对服务器日志，就能找到同一次请求。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := cleanID(c.GetHeader(headerRequestID))
		if id == "" {
			id = newID()
		}
		c.Set(requestIDKey, id)
		c.Header(headerRequestID, id)
		c.Next()
	}
}

// ID 读取当前请求的编号。业务代码打日志时带上它。
func ID(c *gin.Context) string {
	v, _ := c.Get(requestIDKey)
	id, _ := v.(string)
	return id
}

// AccessLog 在请求结束后打一行访问日志。
// 故意不记录请求体：备注和金额没必要留在日志里。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("method=%s path=%s status=%d duration=%s request_id=%s",
			c.Request.Method,
			c.Request.URL.RequestURI(),
			c.Writer.Status(),
			time.Since(start).Truncate(time.Microsecond),
			ID(c),
		)
	}
}

// Recovery 接住处理函数里的 panic，避免一个 bug 把整个进程打崩。
// Gin 自带的 Recovery 返回的是纯文本，前端按 JSON 解析会失败，
// 所以这里改成和别的错误一样的 JSON。
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.Printf("panic request_id=%s err=%v\n%s", ID(c), recovered, debug.Stack())
		c.JSON(http.StatusInternalServerError, gin.H{"ok": false, "error": "服务器内部错误"})
	})
}

const requestIDKey = "request_id"

func newID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// 随机源极端情况下不可用时，退回时间戳，保证请求还能继续。
		return hex.EncodeToString([]byte(time.Now().Format("150405.000000")))[:8]
	}
	return hex.EncodeToString(buf[:])
}

// cleanID 只接受短的、安全的请求号。
// 这个值会写进日志，如果原样收下，别人可以塞换行符伪造日志。
func cleanID(s string) string {
	if s == "" || len(s) > 64 {
		return ""
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-', r == '_':
		default:
			return ""
		}
	}
	return s
}
