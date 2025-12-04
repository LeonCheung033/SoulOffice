/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */
package api

import (
	"SoulOffice/internal/middleware"

	"gitee.com/dn-jinmin/tlog"
	"github.com/gin-gonic/gin"

	"SoulOffice/internal/handler"
	"SoulOffice/internal/svc"
	"SoulOffice/pkg/httpx"
)

type Handler interface {
	InitRegister(*gin.Engine)
}

type handle struct {
	srv  *gin.Engine
	addr string
}

func NewHandle(svc *svc.ServiceContext) *handle {
	h := &handle{
		srv:  gin.New(),
		addr: "0.0.0.0:8080",
	}
	if len(svc.Config.Addr) > 0 {
		h.addr = svc.Config.Addr
	}

	tlog.Init(
		tlog.WithLabel(svc.Config.Tlog.Label),
		tlog.WithMode(svc.Config.Tlog.Mode),
	)

	h.srv.Use(middleware.NewLog().Handler)
	httpx.SetErrorHandler(handler.ErrorHandler)

	// 注册一个健康检查路由
	h.srv.GET("/health", func(ctx *gin.Context) {
		httpx.OkWithData(ctx, map[string]string{"status": "ok"})
	})

	return h
}

func (h *handle) Run() error {
	return h.srv.Run(h.addr)
}
