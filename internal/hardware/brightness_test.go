package hardware

// 背光路径漂移的回归测试。
//
// 事故（2026-12-05）：内核把前置屏从 card0 挪到 card1，配置里存的展开
// 绝对路径 (.../drm/card0/...) 失效，Set/Get 全线报错，而错误被上层
// 吞掉 —— 表现为「自动息屏突然不生效」，日志里一行线索都没有。

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// withDiscover 替换探测函数，返回恢复函数。
func withDiscover(t *testing.T, fn func() string) {
	t.Helper()
	old := discoverBrightness
	discoverBrightness = fn
	t.Cleanup(func() { discoverBrightness = old })
}

// TestSetRecoversFromStalePath 配置里的路径不存在时，应自动探测到真实节点。
func TestSetRecoversFromStalePath(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "brightness")
	if err := os.WriteFile(real, []byte("36000"), 0644); err != nil {
		t.Fatal(err)
	}
	withDiscover(t, func() string { return real })

	br := NewBrightnessController(filepath.Join(dir, "card0-gone", "brightness"), 0, 96000)
	if err := br.Set(0); err != nil {
		t.Fatalf("路径失效时应自动回退探测，got err=%v", err)
	}
	if got := br.Path(); got != real {
		t.Fatalf("应切换真实节点 %s，got %s", real, got)
	}
	b, _ := os.ReadFile(real)
	if v, _ := strconv.Atoi(string(b)); v != 0 {
		t.Fatalf("背光应写成 0，got %d", v)
	}
}

// TestGetRecoversFromStalePath 读路径同样要走兜底（Web 面板亮度控件会用）。
func TestGetRecoversFromStalePath(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "brightness")
	if err := os.WriteFile(real, []byte("12345"), 0644); err != nil {
		t.Fatal(err)
	}
	withDiscover(t, func() string { return real })

	br := NewBrightnessController(filepath.Join(dir, "nope", "brightness"), 0, 96000)
	v, err := br.Get()
	if err != nil {
		t.Fatalf("Get 应走兜底，got err=%v", err)
	}
	if v != 12345 {
		t.Fatalf("应读到 12345，got %d", v)
	}
}

// TestSetBothPathsGone 探测也失败时必须返回错误，不能静默成功。
func TestSetBothPathsGone(t *testing.T) {
	withDiscover(t, func() string { return "" })
	br := NewBrightnessController(filepath.Join(t.TempDir(), "gone"), 0, 96000)
	if err := br.Set(0); err == nil {
		t.Fatal("无可用节点时必须报错，否则上层无法告警")
	}
}

// TestSetClampsToMax 探测到新节点后 max 要同步刷新，不能沿用旧上限。
func TestSetClampsToMax(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "brightness")
	if err := os.WriteFile(real, []byte("0"), 0644); err != nil {
		t.Fatal(err)
	}
	// max_brightness 同目录，ReadMaxBrightness 会读它
	if err := os.WriteFile(filepath.Join(dir, "max_brightness"), []byte("96000"), 0644); err != nil {
		t.Fatal(err)
	}
	withDiscover(t, func() string { return real })

	br := NewBrightnessController("", 0, 36000) // 初始上限偏小
	if err := br.Set(80000); err != nil {
		t.Fatal(err)
	}
	if br.Max() != 96000 {
		t.Fatalf("应刷新 max 为 96000，got %d", br.Max())
	}
	b, _ := os.ReadFile(real)
	if v, _ := strconv.Atoi(string(b)); v != 80000 {
		t.Fatalf("80000 不应被旧上限截断，got %d", v)
	}
}
