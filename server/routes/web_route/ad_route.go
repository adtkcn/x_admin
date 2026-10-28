package web_route

import (
	"x_admin/app/controller/web_ctl"

	"github.com/gin-gonic/gin"
)

// AdWebRoute 广告公开路由（H5/Web C端取数与统计上报，无需登录）
func AdWebRoute(rg *gin.RouterGroup) {
	handle := web_ctl.AdController{}
	adRg := rg.Group("/ad")
	{
		adRg.GET("/position/:code", handle.AdsByPosition)
		adRg.POST("/expose", handle.Expose)
		adRg.POST("/click", handle.Click)
	}
}

func init() {
	webRouteHandlers = append(webRouteHandlers, AdWebRoute)
}
