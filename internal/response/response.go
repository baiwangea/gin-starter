// Package response 统一接口的 JSON 外形。
//
// 成功：{"ok": true, "data": ...}
// 失败：{"ok": false, "error": "给人看的原因"}
//
// 页面只认这一种形状，不用猜这次返回的到底是数组还是对象。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type envelope struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// OK 返回 200。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, envelope{OK: true, Data: data})
}

// Created 返回 201，用于新建成功。
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, envelope{OK: true, Data: data})
}

// Error 返回指定状态码，message 应该是能直接展示给用户的中文。
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, envelope{OK: false, Error: message})
}
