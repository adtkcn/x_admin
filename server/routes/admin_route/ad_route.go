package admin_route

import (
	"x_admin/app/controller/admin_ctl/ad_controller"
	"x_admin/app/middleware"

	"github.com/gin-gonic/gin"
)

// initAdRoute 广告管理路由
func initAdRoute(rg *gin.RouterGroup) {
	position := ad_controller.PositionHandler{}
	item := ad_controller.ItemHandler{}

	// 表单下拉数据：仅需登录
	look := rg.Group("/ad", middleware.LoginAuth())
	{
		look.GET("/position/all", position.All)
	}

	// CRUD：需权限认证（权限标识 = 路径去 /api/ 后 / 转 :）
	auth := rg.Group("/ad", middleware.PermAuth())
	{
		// 广告位
		auth.GET("/position/list", position.List)
		auth.GET("/position/detail", position.Detail)
		auth.POST("/position/add", middleware.RecordLog("广告位新增"), position.Add)
		auth.POST("/position/edit", middleware.RecordLog("广告位编辑"), position.Edit)
		auth.POST("/position/del", middleware.RecordLog("广告位删除"), position.Del)

		// 广告素材（广告位子表）
		auth.GET("/position/item/list", item.List)
		auth.GET("/position/item/detail", item.Detail)
		auth.POST("/position/item/add", middleware.RecordLog("广告素材新增"), item.Add)
		auth.POST("/position/item/edit", middleware.RecordLog("广告素材编辑"), item.Edit)
		auth.POST("/position/item/del", middleware.RecordLog("广告素材删除"), item.Del)
		auth.POST("/position/item/sort", middleware.RecordLog("广告素材排序"), item.Sort)
	}
}

func init() {
	routeHandlers = append(routeHandlers, initAdRoute)
}
