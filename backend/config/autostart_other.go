//go:build !windows

package config

func setAutoStart(bool) error { return nil }
