package execpath_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/lugassawan/tidygo/execpath"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), execpath.Analyzer, "example", "dotimport")
}
