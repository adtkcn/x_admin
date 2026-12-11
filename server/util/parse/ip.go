package parse

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"x_admin/core"

	"github.com/lionsoul2014/ip2region/binding/golang/service"
)

// ipXdbV4Path / ipXdbV6Path 分别是 IPv4、IPv6 归属地库文件路径
const (
	ipXdbV4Path = "public/resources/ip/ip2region_v4.xdb"
	ipXdbV6Path = "public/resources/ip/ip2region_v6.xdb"
)

// ip2region 是基于 ip2region 官方并发安全查询服务的全局实例
var ip2region *service.Ip2Region

func init() {
	ip2region = newIp2Region()
}

// Region IP 归属地解析结果
type Region struct {
	Country  string
	Province string
	City     string
	Operator string
}

var (
	hostIPMu sync.Mutex
	hostIP   string
)

// GetHostIp 获取本地主机出口 IP，结果缓存复用；失败时不缓存，下次调用可重试。
func GetHostIp() string {
	hostIPMu.Lock()
	defer hostIPMu.Unlock()

	if hostIP != "" {
		return hostIP
	}
	conn, err := net.Dial("udp", "114.114.114.114:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	hostIP = conn.LocalAddr().(*net.UDPAddr).IP.String()
	return hostIP
}

// ParseRegion 解析 IP 归属地，查询失败或库未就绪时返回空 Region
func ParseRegion(ip string) Region {
	if ip == "" {
		core.Logger.Errorf("输入ip为空: ip=[%s]", ip)
		return Region{}
	}
	if ip2region == nil {
		core.Logger.Errorf("ip2region 查询服务未初始化: ip=[%s]", ip)
		return Region{}
	}

	region, err := ip2region.Search(ip)
	if err != nil {
		core.Logger.Errorf("解析ip(%s)错误: %s\n", ip, err)
		return Region{}
	}
	// 新版 xdb region 格式：国家|省份|城市|运营商|国家代码，如 中国|广东省|深圳市|电信|CN
	parts := strings.Split(region, "|")
	if len(parts) != 5 {
		core.Logger.Errorf("解析ip返回错误: ip=[%s]", ip)
		return Region{}
	}
	return Region{
		Country:  parts[0],
		Province: parts[1],
		City:     parts[2],
		Operator: parts[3],
	}
}

// newIp2Region 创建向量索引缓存(VIndexCache)的 ip2region 查询服务：
// 该服务并发安全并自动识别 IPv4/IPv6。VIndexCache 仅预载向量索引、查询时按需读文件，
// 内存占用远小于全内存缓存；searchers 为查询器池大小（每次查询借还一个，池满则等待）。
// 初始化失败时返回 nil，由 ParseRegion 在查询前做 nil 检查。
func newIp2Region() *service.Ip2Region {
	v4Config, err := service.NewV4Config(service.VIndexCache, ipXdbV4Path, 20)
	if err != nil {
		fmt.Printf("failed to load v4 config from `%s`: %s\n", ipXdbV4Path, err)
		return nil
	}
	v6Config, err := service.NewV6Config(service.VIndexCache, ipXdbV6Path, 20)
	if err != nil {
		fmt.Printf("failed to load v6 config from `%s`: %s\n", ipXdbV6Path, err)
		return nil
	}
	svc, err := service.NewIp2Region(v4Config, v6Config)
	if err != nil {
		fmt.Printf("failed to create ip2region service: %s\n", err)
		return nil
	}
	return svc
}
