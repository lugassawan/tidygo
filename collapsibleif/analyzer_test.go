package collapsibleif_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/lugassawan/tidygo/collapsibleif"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), collapsibleif.Analyzer, "example")
}
