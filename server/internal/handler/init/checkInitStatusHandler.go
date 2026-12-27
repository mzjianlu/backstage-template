package init

import (
	"net/http"

	logicinit "server/internal/logic/init"
	"server/internal/svc"
	"github.com/mzjianlu/tangyuan/core/httpx"
)

// CheckInitStatusHandler 检查初始化状态，返回创始人枚举。
func CheckInitStatusHandler(svctx *svc.ServiceContext) httpx.HandlerFunc {
	return func(c httpx.Context) {
		status, err := logicinit.NewCheckInitStatusLogic(c, svctx).CheckInitStatus()
		if err != nil {
			c.JSON(http.StatusOK, httpx.Error[any](err.Error(), nil))
			return
		}
		c.JSON(http.StatusOK, httpx.DefaultSuccess(&status))
	}
}
