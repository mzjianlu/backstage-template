package user

import (
	"net/http"

	logicuser "server/internal/logic/user"
	"server/internal/svc"
	"server/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// DisableUserHandler 禁用用户。
func DisableUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var disableReq user.UserDisableRequest
		if err := httpx.ParsePost(c, &disableReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewDisableUserLogic(c, svctx)
		if err := l.DisableUser(&disableReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
