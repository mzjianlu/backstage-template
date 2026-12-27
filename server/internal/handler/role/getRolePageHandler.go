package role

import (
	"net/http"

	logicrole "server/internal/logic/role"
	"server/internal/svc"
	"server/internal/types/req/role"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// GetRolePageHandler 获取角色分页。
func GetRolePageHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var pageReq role.RolePageRequest
		if err := httpx.ParsePost(c, &pageReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicrole.NewGetRolePageLogic(c, svctx)
		page, err := l.GetRolePage(&pageReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccessPage(page))
	}
}
