package generator_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/brpaz/go-test-html-report/internal/generator"
)

const buildFailure = `{"ImportPath":"fx/broken [fx/broken.test]","Action":"build-output","Output":"broken/a_test.go:3:27: undefined: missingFunc\n"}
{"ImportPath":"fx/broken [fx/broken.test]","Action":"build-fail"}
{"Action":"start","Package":"fx/broken"}
{"Action":"output","Package":"fx/broken","Output":"FAIL\tfx/broken [build failed]\n"}
{"Action":"fail","Package":"fx/broken","Elapsed":0,"FailedBuild":"fx/broken [fx/broken.test]"}
`

func generate(t *testing.T, input string, opts ...generator.Option) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "report.html")
	gen, err := generator.New(append([]generator.Option{
		generator.WithInputData([]byte(input)),
		generator.WithOutputFile(out),
	}, opts...)...)
	require.NoError(t, err)

	genErr := gen.Generate(context.Background())
	content, err := os.ReadFile(out)
	require.NoError(t, err)
	return string(content), genErr
}

func TestGenerate_BuildFailure(t *testing.T) {
	t.Parallel()

	html, err := generate(t, buildFailure)

	require.NoError(t, err)
	assert.Contains(t, html, "undefined: missingFunc")
}

func TestGenerate_Summary(t *testing.T) {
	t.Parallel()
	summary := filepath.Join(t.TempDir(), "summary.md")
	require.NoError(t, os.WriteFile(summary, []byte("previous step\n"), 0o600))

	_, err := generate(t, buildFailure, generator.WithSummaryFile(summary), generator.WithFailOnError(true))

	require.ErrorIs(t, err, generator.ErrTestsFailed)
	content, err := os.ReadFile(summary)
	require.NoError(t, err)
	assert.Contains(t, string(content), "previous step")
	assert.Contains(t, string(content), "undefined: missingFunc")
}

func TestGenerate_SubtestNesting(t *testing.T) {
	t.Parallel()

	var input strings.Builder
	// "sub/slash" is a single subtest whose name contains a slash.
	for _, name := range []string{"TestP", "TestP/sub/slash", "TestP/group", "TestP/group/leaf", "TestQ"} {
		fmt.Fprintf(&input, `{"Action":"pass","Package":"pkg","Test":%q}`+"\n", name)
	}

	html, err := generate(t, input.String())
	require.NoError(t, err)

	// The depth of each test is the number of list items enclosing it.
	depths := map[string]int{}
	depth := 0
	for _, match := range regexp.MustCompile(`<li data-name="([^"]*)"|</li>`).FindAllStringSubmatch(html, -1) {
		if match[0] == "</li>" {
			// Other sections have list items too; they never nest.
			depth = max(depth-1, 0)
			continue
		}
		depths[match[1]] = depth
		depth++
	}

	assert.Equal(t, map[string]int{
		"TestP":            0,
		"TestP/sub/slash":  1,
		"TestP/group":      1,
		"TestP/group/leaf": 2,
		"TestQ":            0,
	}, depths)
	assert.Contains(t, html, ">sub/slash<")
	assert.Contains(t, html, ">leaf<")
}
