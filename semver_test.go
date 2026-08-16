package main

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want Version
	}{
		{"1.2.3", Version{1, 2, 3, "", ""}},
		{"v1.2.3", Version{1, 2, 3, "", ""}},
		{"1.2.3-rc.1", Version{1, 2, 3, "rc.1", ""}},
		{"1.2.3-rc.1+build.5", Version{1, 2, 3, "rc.1", "build.5"}},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil {
			t.Fatalf("Parse(%q) 报错: %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("Parse(%q) = %+v, 想要 %+v", c.in, got, c.want)
		}
	}
}

func TestParseBad(t *testing.T) {
	for _, in := range []string{"", "1.2", "x.y.z", "1.2.3.4", "01.2.3"} {
		if _, err := Parse(in); err == nil {
			t.Fatalf("Parse(%q) 应该失败", in)
		}
	}
}

func TestBump(t *testing.T) {
	v, _ := Parse("1.2.3")
	if got := v.Bump("patch"); got.String() != "1.2.4" {
		t.Fatalf("patch bump 应为 1.2.4, 实际 %s", got)
	}
	if got := v.Bump("minor"); got.String() != "1.3.0" {
		t.Fatalf("minor bump 应为 1.3.0, 实际 %s", got)
	}
	if got := v.Bump("major"); got.String() != "2.0.0" {
		t.Fatalf("major bump 应为 2.0.0, 实际 %s", got)
	}
	pre, _ := Parse("1.2.3-rc.1")
	if got := pre.Bump("patch"); got.String() != "1.2.4" {
		t.Fatalf("预发 bump 应清掉标签: %s", got)
	}
}

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.4", "1.2.3", 1},
		{"2.0.0", "1.9.9", 1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"1.0.0-rc.2", "1.0.0-rc.1", 1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
	}
	for _, c := range cases {
		a, _ := Parse(c.a)
		b, _ := Parse(c.b)
		if got := Compare(a, b); got != c.want {
			t.Fatalf("Compare(%q,%q) = %d, 想要 %d", c.a, c.b, got, c.want)
		}
	}
}
