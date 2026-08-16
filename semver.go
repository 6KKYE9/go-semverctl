package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Version 是语义化版本。
type Version struct {
	Major int
	Minor int
	Patch int
	Pre   string // 预发标签，如 "rc.1"，可为空
	Meta  string // 构建元数据，如 "20260816"，可为空
}

// ErrParse 是解析失败。
var ErrParse = errors.New("版本号格式不合法")

// Parse 解析 "v1.2.3" / "1.2.3-rc.1+build" 这类字符串。
func Parse(s string) (Version, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return Version{}, ErrParse
	}

	var ver Version
	core := s
	if i := strings.Index(s, "+"); i >= 0 {
		core = s[:i]
		ver.Meta = s[i+1:]
	}
	if i := strings.Index(core, "-"); i >= 0 {
		ver.Pre = core[i+1:]
		core = core[:i]
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, ErrParse
	}
	maj, err := strconv.Atoi(parts[0])
	if err != nil || maj < 0 || hasLeadingZero(parts[0]) {
		return Version{}, ErrParse
	}
	min, err := strconv.Atoi(parts[1])
	if err != nil || min < 0 || hasLeadingZero(parts[1]) {
		return Version{}, ErrParse
	}
	pat, err := strconv.Atoi(parts[2])
	if err != nil || pat < 0 || hasLeadingZero(parts[2]) {
		return Version{}, ErrParse
	}
	ver.Major, ver.Minor, ver.Patch = maj, min, pat
	return ver, nil
}

func (ver Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", ver.Major, ver.Minor, ver.Patch)
	if ver.Pre != "" {
		s += "-" + ver.Pre
	}
	if ver.Meta != "" {
		s += "+" + ver.Meta
	}
	return s
}

// hasLeadingZero 判断版本号段是否带前导零（"0" 允许，"01" 不允许，SemVer 规范）。
func hasLeadingZero(s string) bool {
	return len(s) > 1 && s[0] == '0'
}

// Bump 升一级，并清掉预发/构建元数据（正式发布）。
func (ver Version) Bump(kind string) Version {
	switch kind {
	case "major":
		ver.Major++
		ver.Minor, ver.Patch = 0, 0
	case "minor":
		ver.Minor++
		ver.Patch = 0
	case "patch":
		ver.Patch++
	}
	ver.Pre, ver.Meta = "", ""
	return ver
}

// Compare 比较版本：a>b 返回 1，a<b 返回 -1，相等返回 0。
// 预发版本低于正式版本（按 semver 规范）。
func Compare(a, b Version) int {
	if c := cmpInt(a.Major, b.Major); c != 0 {
		return c
	}
	if c := cmpInt(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := cmpInt(a.Patch, b.Patch); c != 0 {
		return c
	}
	return cmpPre(a.Pre, b.Pre)
}

func cmpInt(a, b int) int {
	switch {
	case a > b:
		return 1
	case a < b:
		return -1
	default:
		return 0
	}
}

// cmpPre 比较预发标签：都空相等；正式（空）高于预发。
func cmpPre(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) < n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		ai, aerr := strconv.Atoi(as[i])
		bi, berr := strconv.Atoi(bs[i])
		switch {
		case aerr == nil && berr == nil:
			if c := cmpInt(ai, bi); c != 0 {
				return c
			}
		case aerr == nil:
			return -1 // 数字标识低于字母标识
		case berr == nil:
			return 1
		default:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	return cmpInt(len(as), len(bs))
}
