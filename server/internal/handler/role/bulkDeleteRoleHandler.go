package role

import (
	"net/http"

	logicrole "server/internal/logic/role"
	"server/internal/svc"
	"server/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// BulkDeleteRoleHandler 批量删除角色。
func BulkDeleteRoleHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var deleteReq role.RoleBulkDeleteRequest
		if err := httpx.ParsePost(c, &deleteReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewBulkDeleteRoleLogic(c, svctx)
		if err := l.BulkDeleteRole(&deleteReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
