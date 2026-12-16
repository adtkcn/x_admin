package common_schema

type CaptchaGetParams struct {
	CaptchaType string `json:"captchaType"` // 验证码类型
}

// 客户端参数 看自身业务构建即可
type ClientParams struct {
	Token       string `json:"token"`       // 验证token
	PointJson   string `json:"pointJson"`   // 点位坐标JSON
	CaptchaType string `json:"captchaType"` // 验证码类型
}
