package hardware

import (
	"os"
	"path/filepath"
	"strings"
)

func DiscoverHwmonPath(chipName string) string {
	hwmonBase := "/sys/class/hwmon"
	entries, err := os.ReadDir(hwmonBase)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		namePath := filepath.Join(hwmonBase, entry.Name(), "name")
		data, err := os.ReadFile(namePath)
		if err != nil {
			continue
		}

		name := strings.TrimSpace(string(data))
		if strings.Contains(name, chipName) {
			return filepath.Join(hwmonBase, entry.Name())
		}
	}
	return ""
}

func DiscoverCoretempPath() string {
	return DiscoverHwmonPath("coretemp")
}

func DiscoverIT8628Path() string {
	// it86 前缀覆盖 it8613/it8620/it8628 等全系 Super I/O 芯片。
	// R1 早期批次实测上报为 it8620，旧逻辑只认 it87/it8628 会导致
	// 风扇 PWM 与温度源整体失联。
	path := DiscoverHwmonPath("it86")
	if path == "" {
		path = DiscoverHwmonPath("it87")
	}
	if path == "" {
		path = DiscoverHwmonPath("it8628")
	}
	return path
}

func DiscoverNVMePath() string {
	return DiscoverHwmonPath("nvme")
}
