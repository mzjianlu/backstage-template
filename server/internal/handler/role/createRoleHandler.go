package role

import (
	"net/http"

	logicrole "server/internal/logic/role"
	"server/internal/svc"
	"server/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// CreateRoleHandler 创建角色。
func CreateRoleHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var createReq role.RoleCreateRequest
		if err := httpx.ParsePost(c, &createReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewCreateRoleLogic(c, svctx)
		created, err := l.CreateRole(&createReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(created))
	}
}
