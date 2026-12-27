package user

import (
	"net/http"

	logicuser "server/internal/logic/user"
	"server/internal/svc"
	"server/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// GetUserPageHandler 获取用户分页。
func GetUserPageHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var pageReq user.UserPageRequest
		if err := httpx.ParsePost(c, &pageReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewGetUserPageLogic(c, svctx)
		page, err := l.GetUserPage(&pageReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccessPage(page))
	}
}
