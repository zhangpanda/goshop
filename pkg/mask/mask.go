// Package mask 提供敏感字段掩码（对照 ShopXO v6.9.0「敏感数据脱敏」），
// 用于管理端列表/详情等接口输出手机号、邮箱、身份证、姓名时的默认脱敏。
package mask

import "strings"

// Phone 手机号掩码：保留前 3 后 4，中间以 **** 代替（如 138****1234）。
// 长度不足 7 位的号码整体打码，避免过短号码被反推。
func Phone(s string) string {
	r := []rune(strings.TrimSpace(s))
	switch {
	case len(r) == 0:
		return s
	case len(r) < 7:
		return strings.Repeat("*", len(r))
	default:
		return string(r[:3]) + "****" + string(r[len(r)-4:])
	}
}

// Email 邮箱掩码：本地部分保留首字符，其余以 *** 代替（如 z***@example.com）。
func Email(s string) string {
	s = strings.TrimSpace(s)
	at := strings.IndexByte(s, '@')
	if at <= 0 {
		return s
	}
	local := []rune(s[:at])
	if len(local) == 0 {
		return s
	}
	return string(local[0]) + "***" + s[at:]
}

// IDCard 身份证号掩码：保留前 3 后 2，中间打码。
func IDCard(s string) string {
	r := []rune(strings.TrimSpace(s))
	switch {
	case len(r) == 0:
		return s
	case len(r) < 6:
		return strings.Repeat("*", len(r))
	default:
		return string(r[:3]) + strings.Repeat("*", len(r)-5) + string(r[len(r)-2:])
	}
}

// Name 姓名掩码：保留首字，其余以 * 代替（如 张**）。
func Name(s string) string {
	r := []rune(strings.TrimSpace(s))
	switch {
	case len(r) <= 1:
		return s
	default:
		return string(r[0]) + strings.Repeat("*", len(r)-1)
	}
}
