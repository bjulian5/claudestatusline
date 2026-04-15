package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var cacheDirFunc = os.UserCacheDir

const cacheFileName = "rate_limits.json"

func cachePath() (string, error) {
	base, err := cacheDirFunc()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "claudestatusline", cacheFileName), nil
}

func LoadCachedRateLimits() (*RateLimits, error) {
	p, err := cachePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var rl RateLimits
	if err := json.Unmarshal(data, &rl); err != nil {
		return nil, err
	}
	return &rl, nil
}

func SaveCachedRateLimits(rl *RateLimits) error {
	if rl == nil {
		return nil
	}
	p, err := cachePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(rl)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), cacheFileName+".tmp.*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, p)
}
