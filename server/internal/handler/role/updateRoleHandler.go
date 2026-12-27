package role

import (
	"net/http"

	logicrole "server/internal/logic/role"
	"server/internal/svc"
	"server/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// UpdateRoleHandler 更新角色名称和描述。
func UpdateRoleHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var updateReq role.RoleUpdateRequest
		if err := httpx.ParsePost(c, &updateReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewUpdateRoleLogic(c, svctx)
		if err := l.UpdateRole(&updateReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
