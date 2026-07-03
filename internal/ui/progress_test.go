package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProgressBar_Zero(t *testing.T) {
	got := ProgressBar(0)

	assert.Equal(t, "░░░░░░░░░░░░░░░░ 0.0%", got)
}

func TestProgressBar_Half(t *testing.T) {
	got := ProgressBar(50)

	assert.Equal(t, "████████░░░░░░░░ 50.0%", got)
}

func TestProgressBar_Full(t *testing.T) {
	got := ProgressBar(100)

	assert.Equal(t, "████████████████ 100.0%", got)
}
