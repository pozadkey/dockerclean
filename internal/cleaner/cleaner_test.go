package cleaner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSafePrune(t *testing.T) {
	c := NewCleaner()
	result := c.SafePrune()
	assert.IsType(t, true, result)
}

func TestPrune(t *testing.T) {
	c := NewCleaner()
	result := c.Prune()
	assert.IsType(t, true, result)
}
