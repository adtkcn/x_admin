package response

import "x_admin/core/request"

// PageResp 分页响应结构
type PageResp struct {
	Count    int64 `json:"count"`    // 总数
	PageNo   int   `json:"pageNo"`   // 当前页码
	PageSize int   `json:"pageSize"` // 每页数量
	Lists    any   `json:"lists"`    // 数据列表
}

// Page 由分页请求、总数与列表数据构造分页响应，供 controller 统一组装。
func Page(page request.PageReq, count int64, lists any) PageResp {
	return PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    lists,
	}
}
