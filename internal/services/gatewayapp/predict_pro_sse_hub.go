package gatewayapp

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
)

// PredictProSSEConn 单条 Pro 展示 SSE。WxID>0 为 App 连接；WxID=0 为 Hub Admin 连接。
type PredictProSSEConn struct {
	resp *ghttp.Response
	mu   sync.Mutex
	WxID int64
	Done chan struct{}
	once sync.Once
}

// NewPredictProSSEConn 包装已写入 SSE 头的响应。
func NewPredictProSSEConn(resp *ghttp.Response, wxID int64) *PredictProSSEConn {
	return &PredictProSSEConn{resp: resp, WxID: wxID, Done: make(chan struct{})}
}

// Close 通知 handler 结束循环。
func (c *PredictProSSEConn) Close() {
	if c == nil {
		return
	}
	c.once.Do(func() { close(c.Done) })
}

// WriteEvent 写入 event/data 并 Flush。
func (c *PredictProSSEConn) WriteEvent(event, data string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.resp.Writer.Write([]byte("event: " + event + "\ndata: " + data + "\n\n")); err != nil {
		return err
	}
	c.resp.Flush()
	return nil
}

// WriteComment 写入心跳注释。
func (c *PredictProSSEConn) WriteComment(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.resp.Writer.Write([]byte(": " + text + "\n\n")); err != nil {
		return err
	}
	c.resp.Flush()
	return nil
}

// PredictProSSEHub 按 deviceNo 管理 App / Hub Pro SSE。
type PredictProSSEHub struct {
	mu    sync.RWMutex
	byDev map[string]map[*PredictProSSEConn]struct{}
}

var defaultPredictProSSEHub = &PredictProSSEHub{byDev: make(map[string]map[*PredictProSSEConn]struct{})}

// PredictProSSE 进程内 Hub。
func PredictProSSE() *PredictProSSEHub {
	return defaultPredictProSSEHub
}

// Register 加入设备分组。
func (h *PredictProSSEHub) Register(deviceNo string, conn *PredictProSSEConn) {
	if deviceNo == "" || conn == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	m, ok := h.byDev[deviceNo]
	if !ok {
		m = make(map[*PredictProSSEConn]struct{})
		h.byDev[deviceNo] = m
	}
	m[conn] = struct{}{}
}

// Unregister 移除连接。
func (h *PredictProSSEHub) Unregister(deviceNo string, conn *PredictProSSEConn) {
	if deviceNo == "" || conn == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if m, ok := h.byDev[deviceNo]; ok {
		delete(m, conn)
		if len(m) == 0 {
			delete(h.byDev, deviceNo)
		}
	}
}

// Broadcast 向该设备 Hub 连接与仍合格的 App 连接推送展示帧。
func (h *PredictProSSEHub) Broadcast(ctx context.Context, deviceNo, payload string) {
	h.mu.RLock()
	m := h.byDev[deviceNo]
	conns := make([]*PredictProSSEConn, 0, len(m))
	for conn := range m {
		conns = append(conns, conn)
	}
	h.mu.RUnlock()
	for _, conn := range conns {
		if conn.WxID > 0 {
			allowed, err := VoicePredictProSSEAllowed(ctx, conn.WxID, deviceNo)
			if err != nil || !allowed {
				conn.Close()
				continue
			}
		}
		if err := conn.WriteEvent("predict-pro", payload); err != nil {
			glog.Warningf(ctx, "[gateway-app-predict-pro-sse] 下发失败 deviceNo=%s err=%v", deviceNo, err)
			conn.Close()
		}
	}
}
