package common_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/common_schema"
	"x_admin/app/service/common_service"
	"x_admin/config"
	"x_admin/core/request"
	"x_admin/core/response"
)

// AlbumHandler 相册控制器
type AlbumHandler struct{}

// @Summary		相册文件列表
// @Description	获取相册文件列表
// @Tags			common_album-相册管理
// @Param			token		header		string																				true	"token"
// @Param			pageNo		query		int																					true	"页码"
// @Param			pageSize	query		int																					true	"每页数量"
// @Param			cid			query		string																				false	"分类ID"
// @Param			name		query		string																				false	"文件名"
// @Param			ext			query		[]string																			false	"文件扩展名"
// @Success		200			{object}	response.Response{data=response.PageResp{lists=common_schema.CommonAlbumListResp}}	"成功"
// @Router			/api/admin/common/album/list [get]
func (ah AlbumHandler) AlbumList(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	listReq, errs := request.BindQuery[common_schema.CommonAlbumListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	var adminId = config.AdminConfig.GetAdminId(c)
	lists, count, err := common_service.AlbumService.AlbumList(adminId, page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary		相册文件重命名
// @Description	相册文件重命名
// @Tags			common_album-相册管理
// @Param			token	header		string				true	"token"
// @Param			id		body		string				true	"文件ID"
// @Param			name	body		string				true	"新文件名"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/common/album/rename [post]
func (ah AlbumHandler) AlbumRename(c *gin.Context) {
	rnReq, errs := request.BindJSON[common_schema.CommonAlbumRenameReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, common_service.AlbumService.AlbumRename(rnReq.ID, rnReq.Name))
}

// @Summary		相册文件移动
// @Description	相册文件移动到指定分类
// @Tags			common_album-相册管理
// @Param			token	header		string				true	"token"
// @Param			ids		body		[]string			true	"文件ID列表"
// @Param			cid		body		string				true	"目标分类ID"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/common/album/move [post]
func (ah AlbumHandler) AlbumMove(c *gin.Context) {
	mvReq, errs := request.BindJSON[common_schema.CommonAlbumMoveReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, common_service.AlbumService.AlbumMove(mvReq.Ids, mvReq.Cid))
}

// @Summary		相册文件删除
// @Description	删除相册文件
// @Tags			common_album-相册管理
// @Param			token	header		string				true	"token"
// @Param			ids		body		[]string			true	"文件ID列表"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/common/album/del [post]
func (ah AlbumHandler) AlbumDel(c *gin.Context) {
	delReq, errs := request.BindJSON[common_schema.CommonAlbumDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, common_service.AlbumService.AlbumDel(delReq.Ids))
}

// @Summary		相册文件挂载（从已上传文件）
// @Description	把上传后登记的文件（file_hash_id）挂载到相册分类：新建相册行并关联文件引用
// @Tags			common_album-相册管理
// @Param			token	header		string														true	"token"
// @Param			data	body		common_schema.CommonAlbumAddFromFileReq						true	"新增参数"
// @Success		200		{object}	response.Response{data=common_schema.CommonAlbumListResp}	"成功"
// @Router			/api/admin/common/album/albumAddFromFile [post]
func (ah AlbumHandler) AlbumAddFromFile(c *gin.Context) {
	req, errs := request.BindJSON[common_schema.CommonAlbumAddFromFileReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	adminId := config.AdminConfig.GetAdminId(c)
	resp, err := common_service.AlbumService.AlbumAddFromFileRef(req.FileHashId, req.FileName, req.Cid, adminId)
	response.SendJSON(c, resp, err)
}

// @Summary		类目列表
// @Description	获取相册类目列表
// @Tags			common_album-相册管理
// @Param			token	header		string														true	"token"
// @Param			name	query		string														false	"类目名称"
// @Success		200		{object}	response.Response{data=[]common_schema.CommonCateListResp}	"成功"
// @Router			/api/admin/common/album/cateList [get]
func (ah AlbumHandler) CateList(c *gin.Context) {
	listReq, errs := request.BindQuery[common_schema.CommonCateListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	var adminId = config.AdminConfig.GetAdminId(c)
	res, err := common_service.AlbumService.CateList(adminId, listReq)
	response.SendJSON(c, res, err)
}

// @Summary		类目新增
// @Description	新增相册类目
// @Tags			common_album-相册管理
// @Param			token	header		string							true	"token"
// @Param			data	body		common_schema.CommonCateAddReq	true	"新增参数"
// @Success		200		{object}	response.Response{data=string}	"成功"
// @Router			/api/admin/common/album/cateAdd [post]
func (ah AlbumHandler) CateAdd(c *gin.Context) {
	addReq, errs := request.BindJSON[common_schema.CommonCateAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	var adminId = config.AdminConfig.GetAdminId(c)
	createId, e := common_service.AlbumService.CateAdd(adminId, addReq)
	response.SendJSON(c, createId, e)
}

// @Summary		类目重命名
// @Description	相册类目重命名
// @Tags			common_album-相册管理
// @Param			token	header		string				true	"token"
// @Param			id		body		string				true	"类目ID"
// @Param			name	body		string				true	"新类目名称"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/common/album/cateRename [post]
func (ah AlbumHandler) CateRename(c *gin.Context) {
	rnReq, errs := request.BindJSON[common_schema.CommonCateRenameReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, common_service.AlbumService.CateRename(rnReq.ID, rnReq.Name))
}

// @Summary		类目删除
// @Description	删除相册类目
// @Tags			common_album-相册管理
// @Param			token	header		string				true	"token"
// @Param			id		body		string				true	"类目ID"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/common/album/cateDel [post]
func (ah AlbumHandler) CateDel(c *gin.Context) {
	delReq, errs := request.BindJSON[common_schema.CommonCateDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, common_service.AlbumService.CateDel(delReq.ID))
}
