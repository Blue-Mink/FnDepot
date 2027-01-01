package api

import (
	"net/http"
)

// handleAppAccel 管理「按应用加速」：只对勾选的、有独立服务账号的原生应用
// 建立 UID 级的 iptables REDIRECT 规则，且只劫持 GitHub 系域名。
//
//	GET  /api/appaccel          查询状态与可选应用列表
//	PUT  /api/appaccel          开启/关闭并应用规则
//	                             body: {"enabled":bool,"selected_apps":[...],"ca_fallback":bool}
//
// 默认关闭：没有任何勾选或 enabled=false 时不会建链、不启监听、不动 iptables。
// 这是一个高风险操作：错误配置可能让应用无法访问 HTTPS。因此所有变更都经
// App.SetAppAccel 做「先撤后建 + 失败回滚」，并在 UI 上明确风险与边界。
func (s *Server) handleAppAccel(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		st := s.app.AppAccel().Status()
		// Status() 不持有 config，SelectedApps 会从持久化配置回填，
		// 否则 GET 恒返回 null，界面误以为"没勾对"。
		if cfg := s.app.CurrentConfig(); cfg != nil {
			st.SelectedApps = cfg.AppAccel.SelectedApps
		}
		writeOK(w, st)
	case http.MethodPut, http.MethodPost:
		var body struct {
			Enabled    bool     `json:"enabled"`
			Selected   []string `json:"selected_apps"`
			CAFallback *bool    `json:"ca_fallback"`
		}
		if err := decodeBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, "%v", err)
			return
		}
		st, err := s.app.SetAppAccel(body.Enabled, body.Selected, body.CAFallback)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "%v", err)
			return
		}
		writeOK(w, st)
	default:
		writeError(w, http.StatusMethodNotAllowed, "不支持的方法")
	}
}
