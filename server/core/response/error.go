package response

import (
	"errors"
	"regexp"
	"strings"
	"x_admin/core"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// 不同错误码的 MySQL 消息格式不同，各自使用专属规则，避免通用正则误匹配。
var (
	mysqlColumnPattern    = regexp.MustCompile(`(?i)\bcolumn\s+['\x60]?([^'\x60\s]+)['\x60]?`)                   // 1048, 1054
	mysqlKeyPattern       = regexp.MustCompile(`(?i)\bkey\s+['\x60]?([^'\x60\s]+)['\x60]?`)                      // 1062
	mysqlDropPattern      = regexp.MustCompile(`(?i)\bdrop\s+(?:index\s+|key\s+)?['\x60]?([^'\x60\s]+)['\x60]?`) // 1091
	mysqlForColumnPattern = regexp.MustCompile(`(?i)\bfor\s+column\s+['\x60]?([^'\x60\s]+)['\x60]?`)             // 1264, 1366, 1406
	mysqlFieldPattern     = regexp.MustCompile(`(?i)\bfield\s+['\x60]?([^'\x60\s]+)['\x60]?`)                    // 1364
)

// mysqlField 按错误码选择对应的提取规则。
// 例如 1366 的消息里同时含有错误值和字段名，只有 for column 后才能安全提取。
func mysqlField(err *mysql.MySQLError) string {
	var pattern *regexp.Regexp
	switch err.Number {
	case 1048, 1054: // Column 'x' cannot be null / Unknown column 'x' in ...
		pattern = mysqlColumnPattern
	case 1062: // Duplicate entry 'x' for key 'y'
		pattern = mysqlKeyPattern
	case 1091: // Can't DROP 'x'; check that column/key exists
		pattern = mysqlDropPattern
	case 1264, 1366, 1406: // Out of range / Incorrect string / Data too long for column 'x'
		pattern = mysqlForColumnPattern
	case 1364: // Field 'x' doesn't have a default value
		pattern = mysqlFieldPattern
	default:
		return ""
	}
	m := pattern.FindStringSubmatch(err.Message)
	if len(m) < 2 || strings.EqualFold(m[1], "PRIMARY") {
		return ""
	}
	return m[1]
}

// fieldMessage 生成带字段名的提示；field 为空时回退到通用文案。
func fieldMessage(field, withField, plain string) string {
	if field == "" {
		return plain
	}
	return "字段 " + field + " " + withField
}

// Resolve 把 error 翻译成业务响应三元组。
// needLog 为 true 表示未识别的错误（需要记录日志、对外隐藏细节）。
//
// 翻译优先级：业务错误 Response > MySQL 错误 > 记录不存在 > 其它
func Resolve(err error) (code int, msg string, data any, needLog bool) {
	// 业务错误：使用 errors.As 以支持 fmt.Errorf("xxx: %w", err) 的多层包裹
	var rt Response
	if errors.As(err, &rt) {
		return rt.GetCode(), rt.GetMessage(), rt.Data, false
	}
	// 数据库错误
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		resp, known := mysqlResp(mysqlErr)
		return resp.GetCode(), resp.GetMessage(), nil, !known
	}
	// 记录不存在
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Failed.GetCode(), "数据不存在", nil, false
	}
	// 未知错误：对外统一文案，细节只进日志
	return SystemError.GetCode(), SystemError.GetMessage(), nil, true
}

// mysqlResp MySQL 错误码映射，known 表示是否为已识别的错误码
func mysqlResp(mysqlErr *mysql.MySQLError) (resp Response, known bool) {
	field := mysqlField(mysqlErr)
	switch mysqlErr.Number {
	case 1048: // Column cannot be null
		return SystemError.SetMessage(fieldMessage(field, "不能为空", "不能为空")), true
	case 1050: // Table already exists
		return SystemError.SetMessage("数据表已存在"), true
	case 1051, 1146: // Unknown table / Table doesn't exist
		return SystemError.SetMessage("数据表不存在"), true
	case 1054: // Unknown column
		return SystemError.SetMessage(fieldMessage(field, "不存在", "字段不存在")), true
	case 1062: // Duplicate entry（主键或唯一索引冲突）
		return SystemError.SetMessage(fieldMessage(field, "的数据已存在", "数据已存在")), true
	case 1091: // Can't drop; check that column/key exists
		return SystemError.SetMessage(fieldMessage(field, "不存在", "字段或索引不存在")), true
	case 1136: // Column count doesn't match value count
		return SystemError.SetMessage("字段数量与值数量不匹配"), true
	case 1205: // Lock wait timeout exceeded
		return SystemError.SetMessage("操作超时，请稍后重试"), true
	case 1213: // Deadlock found
		return SystemError.SetMessage("操作冲突，请稍后重试"), true
	case 1216, 1217: // Foreign key constraint fails on update / delete
		return SystemError.SetMessage("外键约束失败"), true
	case 1264, 1690: // Out of range value for column / BIGINT value is out of range
		return SystemError.SetMessage(fieldMessage(field, "数值超出范围", "数值超出范围")), true
	case 1364: // Field doesn't have a default value
		return SystemError.SetMessage(fieldMessage(field, "缺少默认值", "字段缺少默认值")), true
	case 1366: // Incorrect string value
		return SystemError.SetMessage(fieldMessage(field, "的字符串格式或编码不正确", "字符串格式或编码不正确")), true
	case 1390: // Prepared statement contains too many placeholders
		return SystemError.SetMessage("查询条件过多"), true
	case 1406: // Data too long for column
		return SystemError.SetMessage(fieldMessage(field, "长度超出限制", "数据长度超出限制")), true
	case 1411: // Incorrect datetime value
		return SystemError.SetMessage("日期时间格式不正确"), true
	case 1451: // Cannot delete or update a parent row
		return SystemError.SetMessage("关联数据存在，不能删除"), true
	case 1452: // Cannot add or update a child row
		return SystemError.SetMessage("外键约束失败"), true
	case 1525: // Incorrect DATE value
		return SystemError.SetMessage("日期格式不正确"), true
	case 1701: // Cannot truncate a table referenced in a foreign key constraint
		return SystemError.SetMessage("存在外键关联，不能清空表"), true
	case 2006, 2013: // MySQL server has gone away / Lost connection to MySQL server
		return SystemError.SetMessage("数据库连接已断开，请稍后重试"), false
	default:
		return SystemError.SetMessage("数据库错误"), false
	}
}

// ========== service 层错误构造辅助 ==========

// CheckErr 把内部错误转成业务错误上抛，template 支持 fmt 格式化参数
func CheckErr(err error, message string) error {
	if err == nil {
		return nil
	}
	core.Logger.Error("CheckErr:", err)

	return SystemError.SetMessage(message)
}

// CheckDBErr 数据库查询错误统一处理：
// 注意：仅用于「直接操作 DB」的场景。若 err 来自其它 service（内部已包装为业务错误），
// 应直接透传，不要再次包装。
func CheckDBErr(err error, notFoundMsg, failMsg string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return SystemError.SetMessage(notFoundMsg)
	}
	core.Logger.Error("CheckDBErr: " + failMsg + ", err: " + err.Error())
	return SystemError.SetMessage(failMsg)
}
