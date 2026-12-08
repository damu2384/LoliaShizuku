package config

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

func setAutoStart(enabled bool) error {
	const path = `Software\Microsoft\Windows\CurrentVersion\Run`
	const name = "LoliaShizuku"
	if !enabled {
		key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer key.Close()
		err = key.DeleteValue(name)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(name, fmt.Sprintf(`"%s"`, exe))
}
