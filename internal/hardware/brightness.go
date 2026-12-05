package hardware

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

type BrightnessController struct {
	mu   sync.Mutex
	path string
	min  int
	max  int
}

func NewBrightnessController(path string, min, max int) *BrightnessController {
	return &BrightnessController{path: path, min: min, max: max}
}

// discoverBrightness 可被测试替换，避免绑死真实 /sys/class/backlight。
var discoverBrightness = DiscoverBrightnessPath

// resolveLocked 确保 path 指向一个真实存在的节点，否则现场重新探测。
//
// 为什么需要它：内核给 DRM 卡分配的编号不稳定 —— 装上 it87 驱动、接上
// HDMI、换内核版本都可能让前置屏从 card0 挪到 card1（实测同一台机器
// 在两次重启间两种都出现过）。配置里存的若是展开后的绝对路径
// （.../drm/card0/card0-DSI-1/intel_backlight/brightness），编号一变就
// 永久失效，而且失效是静默的：WriteFile 的错误被调用方吞掉，用户只看到
// 「自动息屏不生效」，日志里连一行报错都没有。
//
// /sys/class/backlight/intel_backlight 是指向当前真实节点的稳定软链，
// 所以这里顺着它重新定位，顺便把 max_brightness 也刷新一遍。
func (b *BrightnessController) resolveLocked() {
	if b.path != "" {
		if _, err := os.Stat(b.path); err == nil {
			return
		}
	}
	p := discoverBrightness()
	if p == "" {
		return
	}
	b.path = p
	if m := ReadMaxBrightness(p, 0); m > 0 {
		b.max = m
	}
}

// Path 返回当前实际生效的节点路径（诊断用）。
func (b *BrightnessController) Path() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.path
}

func (b *BrightnessController) Get() (int, error) {
	b.mu.Lock()
	b.resolveLocked()
	path := b.path
	b.mu.Unlock()
	if path == "" {
		return 0, os.ErrNotExist
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func (b *BrightnessController) Set(value int) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.resolveLocked()
	if b.path == "" {
		return os.ErrNotExist
	}
	if value < b.min {
		value = b.min
	}
	if value > b.max {
		value = b.max
	}
	err := os.WriteFile(b.path, []byte(strconv.Itoa(value)), 0644)
	if err != nil {
		// 写失败可能正是设备刚换了编号：重置 path 重新探测后再试一次。
		before := b.path
		b.path = ""
		b.resolveLocked()
		if b.path != "" && b.path != before {
			return os.WriteFile(b.path, []byte(strconv.Itoa(value)), 0644)
		}
	}
	return err
}

// Max 返回硬件背光上限（读自 max_brightness），供接口层做入参校验，
// 避免越界值被原样写进配置文件持久化。
func (b *BrightnessController) Max() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.max
}
