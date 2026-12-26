package autostart

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

const runKey, valueName = `Software\Microsoft\Windows\CurrentVersion\Run`, "Bindnet"

func Enabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	_, _, err = key.GetStringValue(valueName)
	return err == nil
}

func Set(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		if err := key.DeleteValue(valueName); !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	binary, err := program()
	if err != nil {
		return err
	}
	return key.SetStringValue(valueName, `"`+binary+`" `+Flag)
}
