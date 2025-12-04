/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */
package ws

import (
	"SoulOffice/internal/svc"
	"fmt"
	"net/http"
)

type Ws struct {
	svc *svc.ServiceContext
}

func NewWs(svc *svc.ServiceContext) *Ws {
	return &Ws{svc: svc}
}

func (s *Ws) Run() {
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "WebSocket endpoint - not implemented yet")
	})
	fmt.Println("启动websocket服务", s.svc.Config.Ws.Addr)
	http.ListenAndServe(s.svc.Config.Ws.Addr, nil)
}
