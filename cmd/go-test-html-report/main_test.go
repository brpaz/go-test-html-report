package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommand(t *testing.T) {
	t.Parallel()

	const failing = `{"Action":"fail","Package":"pkg","Test":"TestX"}`

	run := func(t *testing.T, stdin string, args ...string) error {
		t.Helper()
		args = append([]string{"go-test-html-report", "-o", filepath.Join(t.TempDir(), "r.html")}, args...)
		return newCommand(strings.NewReader(stdin)).Run(context.Background(), args)
	}

	t.Run("reads stdin by default and ignores test failures", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, run(t, failing))
	})

	t.Run("fail-on-error returns an error for failed tests", func(t *testing.T) {
		t.Parallel()
		assert.Error(t, run(t, failing, "--fail-on-error"))
	})

	t.Run("missing input file is an error", func(t *testing.T) {
		t.Parallel()
		assert.Error(t, run(t, "", "-i", "nope.json"))
	})
}
