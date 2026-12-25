//go:build windows

package winapi

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	DefaultRunSubkey    = `Software\Microsoft\Windows\CurrentVersion\Run`
	DefaultRunValueName = "MemoFlow"
)

func SetAutostart(subkey, valueName, exePath string, enabled bool) error {
	if subkey == "" {
		subkey = DefaultRunSubkey
	}
	if valueName == "" {
		valueName = DefaultRunValueName
	}

	if enabled {
		if strings.TrimSpace(exePath) == "" {
			return errors.New("无法确定程序路径，设置开机自启失败")
		}
		k, _, err := registry.CreateKey(registry.CURRENT_USER, subkey, registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("打开开机自启注册表项失败: %w", err)
		}
		defer k.Close()
		cmd := fmt.Sprintf(`"%s" --minimized`, exePath)
		return k.SetStringValue(valueName, cmd)
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, subkey, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer k.Close()
	if err := k.DeleteValue(valueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func GetAutostartStatus(subkey, valueName string) (bool, string, error) {
	if subkey == "" {
		subkey = DefaultRunSubkey
	}
	if valueName == "" {
		valueName = DefaultRunValueName
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, subkey, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, "", nil
		}
		return false, "", err
	}
	defer k.Close()

	val, _, err := k.GetStringValue(valueName)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, "", nil
		}
		return false, "", err
	}
	return strings.TrimSpace(val) != "", val, nil
}
