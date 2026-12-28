package role

import (
	"net/http"

	logicrole "server/internal/logic/role"
	"server/internal/svc"
	"server/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// DisableRoleHandler 禁用角色。
func DisableRoleHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var disableReq role.RoleDisableRequest
		if err := httpx.ParsePost(c, &disableReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewDisableRoleLogic(c, svctx)
		if err := l.DisableRole(&disableReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
