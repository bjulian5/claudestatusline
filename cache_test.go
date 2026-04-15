package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withTempCacheDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	orig := cacheDirFunc
	cacheDirFunc = func() (string, error) { return dir, nil }
	t.Cleanup(func() { cacheDirFunc = orig })
	return dir
}

func TestSaveLoadRoundTrip(t *testing.T) {
	withTempCacheDir(t)

	in := &RateLimits{
		FiveHour: &RateWindow{UsedPercentage: 22, ResetsAt: 1_700_000_000},
		SevenDay: &RateWindow{UsedPercentage: 8, ResetsAt: 1_700_500_000},
	}
	require.NoError(t, SaveCachedRateLimits(in))

	out, err := LoadCachedRateLimits()
	require.NoError(t, err)
	require.NotNil(t, out)
	require.NotNil(t, out.FiveHour)
	require.NotNil(t, out.SevenDay)
	assert.Equal(t, 22.0, out.FiveHour.UsedPercentage)
	assert.Equal(t, int64(1_700_000_000), out.FiveHour.ResetsAt)
	assert.Equal(t, 8.0, out.SevenDay.UsedPercentage)
}

func TestLoadMissingReturnsError(t *testing.T) {
	withTempCacheDir(t)
	_, err := LoadCachedRateLimits()
	assert.Error(t, err)
}

func TestSaveNilIsNoop(t *testing.T) {
	dir := withTempCacheDir(t)
	assert.NoError(t, SaveCachedRateLimits(nil))
	_, err := os.Stat(filepath.Join(dir, "claudestatusline", cacheFileName))
	assert.True(t, os.IsNotExist(err), "cache file should not be created when saving nil")
}

func TestSavePartial(t *testing.T) {
	withTempCacheDir(t)
	in := &RateLimits{SevenDay: &RateWindow{UsedPercentage: 42, ResetsAt: 1}}
	require.NoError(t, SaveCachedRateLimits(in))
	out, err := LoadCachedRateLimits()
	require.NoError(t, err)
	assert.Nil(t, out.FiveHour)
	require.NotNil(t, out.SevenDay)
	assert.Equal(t, 42.0, out.SevenDay.UsedPercentage)
}
