package base62

import "strings"

// 标准 62 进制字符集（0-9 a-z A-Z）
var (
	BaseStr string
	baseIdx uint64
)

// MustInit 初始化 base62 进制字符集
func MustInit(baseStr string) {
	if len(baseStr) == 0 {
		panic("baseStr cannot be empty")
	}
	BaseStr = baseStr
	baseIdx = uint64(len(BaseStr))
}

// Encode 十进制数字 转 62进制字符串（短链接用）
func Encode(num uint64) string {
	if num == 0 {
		return "0"
	}

	var res []byte
	for num > 0 {
		rem := num % baseIdx
		res = append(res, BaseStr[rem])
		num = num / baseIdx
	}

	// 反转
	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}

	return string(res)
}

// Decode 62进制字符串 转回 十进制数字
func Decode(s string) uint64 {
	var num uint64
	for _, c := range s {
		idx := uint64(strings.Index(BaseStr, string(c)))
		num = num*baseIdx + idx
	}
	return num
}
