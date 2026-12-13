package model

import (
	"strconv"
	"strings"
)

// 金额在整个项目里用「分」保存，也就是整数。
//
// 不要用 float64。0.1 这样的小数在二进制里存不准，
// 账本加着加着会出现 12.5000000001 这种数。
// 18.50 元在数据库里是 1850，展示时再除以 100。

const maxYuan int64 = 100_000_000 // 1 亿元，挡住明显手滑

// YuanToCents 把用户输入的金额字符串换成「分」。
// 接受 "12"、"12.5"、"12.50"、".5"，不接受千分位逗号和超过两位的小数。
func YuanToCents(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, Invalid("请填写金额")
	}
	if strings.HasPrefix(s, "-") {
		return 0, Invalid("金额必须大于 0")
	}
	if strings.ContainsAny(s, ",，") {
		return 0, Invalid("金额不要加千分位逗号，例如 1234.50")
	}
	if strings.Contains(s, "¥") || strings.Contains(s, "￥") {
		return 0, Invalid("金额不用写货币符号，例如 12.50")
	}
	s = strings.TrimPrefix(s, "+")

	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, Invalid("金额格式不正确，例如 12.50")
	}

	yuanPart := parts[0]
	if yuanPart == "" {
		// ".5" 这种写法当成 0.5 元。
		yuanPart = "0"
	}
	if !isDigits(yuanPart) {
		return 0, Invalid("金额格式不正确，请用半角数字，例如 12.50")
	}

	fracText := ""
	if len(parts) == 2 {
		fracText = parts[1]
		// 小数点后面只允许两位。这里都是 ASCII 数字，用字节长度即可。
		if len(fracText) > 2 {
			return 0, Invalid("金额最多保留两位小数")
		}
		if fracText != "" && !isDigits(fracText) {
			return 0, Invalid("金额格式不正确，请用半角数字，例如 12.50")
		}
	}
	for len(fracText) < 2 {
		fracText += "0"
	}

	yuan, err := strconv.ParseInt(yuanPart, 10, 64)
	if err != nil {
		return 0, Invalid("金额过大")
	}
	frac, err := strconv.ParseInt(fracText, 10, 64)
	if err != nil {
		return 0, Invalid("金额格式不正确，例如 12.50")
	}

	// 先判断上限再做乘法，避免 yuan*100 溢出。
	if yuan > maxYuan || (yuan == maxYuan && frac > 0) {
		return 0, Invalid("金额不能超过 1 亿元")
	}
	cents := yuan*100 + frac
	if cents <= 0 {
		return 0, Invalid("金额必须大于 0")
	}
	return cents, nil
}

// FormatYuan 把「分」格式化成给人看的元，始终保留两位小数。
// 负数用于月结余（花的比挣的多）。
func FormatYuan(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return sign + strconv.FormatInt(cents/100, 10) + "." + twoDigits(cents%100)
}

func twoDigits(n int64) string {
	if n < 10 {
		return "0" + strconv.FormatInt(n, 10)
	}
	return strconv.FormatInt(n, 10)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
