package base

import (
	"net/http"

	logicbase "server/internal/logic/base"
	"server/internal/svc"
	"server/internal/types/req/base"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// RefreshTokenHandler 刷新访问令牌（白名单）。
func RefreshTokenHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		var refreshTokenReq base.RefreshTokenRequest
		if err := httpx.ParsePost(c, &refreshTokenReq); err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}

		l := logicbase.NewRefreshTokenLogic(c, svctx)
		refreshTokenResp, err := l.RefreshToken(&refreshTokenReq)
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(refreshTokenResp))
	}
}
