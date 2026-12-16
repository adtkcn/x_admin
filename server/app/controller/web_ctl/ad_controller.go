package web_ctl

import (
	"x_admin/app/schema/ad_schema"
	"x_admin/app/service/ad_service"
	"x_admin/core/response"
	"x_admin/util"

	"github.com/gin-gonic/gin"
)

// AdController 广告公开接口（H5/Web C端，无需登录）
type AdController struct{}

// @Summary		按广告位取广告
// @Description	按广告位编码返回在投素材与位置元信息（类型/宽高），仅启用中且在生效窗口内的素材
// @Tags			ad-C端取数
// @Param			code	path		string												true	"广告位编码"
// @Success		200		{object}	response.Response{data=ad_schema.PositionAdResp}	"成功"
// @Router			/api/web/ad/position/{code} [get]
func (h AdController) AdsByPosition(c *gin.Context) {
	res, err := ad_service.PositionService.GetByPositionCode(c.Param("code"))
	response.SendJSON(c, res, err)
}

// @Summary		广告曝光上报
// @Description	素材曝光一次即累加其与所属广告位的曝光计数（不做去重，仅累计）
// @Tags			ad-C端取数
// @Param			data	body		ad_schema.ItemEventReq	true	"素材ID"
// @Success		200		{object}	response.Response		"成功"
// @Router			/api/web/ad/expose [post]
func (h AdController) Expose(c *gin.Context) {
	var req ad_schema.ItemEventReq
	if response.IsFail(c, util.VerifyUtil.VerifyBody(c, &req)) {
		return
	}
	response.SendJSON(c, nil, ad_service.ItemService.RecordEvent(req.ID, true))
}

// @Summary		广告点击上报
// @Description	素材点击一次即累加其与所属广告位的点击计数（不做去重，仅累计）
// @Tags			ad-C端取数
// @Param			data	body		ad_schema.ItemEventReq	true	"素材ID"
// @Success		200		{object}	response.Response		"成功"
// @Router			/api/web/ad/click [post]
func (h AdController) Click(c *gin.Context) {
	var req ad_schema.ItemEventReq
	if response.IsFail(c, util.VerifyUtil.VerifyBody(c, &req)) {
		return
	}
	response.SendJSON(c, nil, ad_service.ItemService.RecordEvent(req.ID, false))
}
