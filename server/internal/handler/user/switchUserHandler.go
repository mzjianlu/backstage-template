package user

import (
	"net/http"

	logicuser "server/internal/logic/user"
	"server/internal/svc"
	"server/internal/types/req/user"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// SwitchUserHandler 切换用户启用状态。
func SwitchUserHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var switchReq user.UserSwitchRequest
		if err := httpx.ParsePost(c, &switchReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicuser.NewSwitchUserLogic(c, svctx)
		if err := l.SwitchUser(&switchReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess[any](nil))
	}
}
