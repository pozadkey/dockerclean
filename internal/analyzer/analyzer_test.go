package analyzer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatBytes(t *testing.T) {
	assert.Equal(t, "512 B", formatBytes(512))
	assert.Equal(t, "1.00 KB", formatBytes(1024))
	assert.Equal(t, "1.00 MB", formatBytes(1024*1024))
	assert.Equal(t, "1.00 GB", formatBytes(1024*1024*1024))
}

func TestGetDiskUsagePercent(t *testing.T) {
	percent, err := getDiskUsagePercent()
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, percent, float64(0))
	assert.LessOrEqual(t, percent, float64(100))
}

func TestAnalyzeDocker(t *testing.T) {
	report, err := AnalyzeDocker()
	assert.NoError(t, err)
	assert.NotNil(t, report)
	assert.GreaterOrEqual(t, report.Total, float64(0))
	assert.GreaterOrEqual(t, report.Images, float64(0))
	assert.GreaterOrEqual(t, report.Containers, float64(0))
	assert.GreaterOrEqual(t, report.Volumes, float64(0))
}
