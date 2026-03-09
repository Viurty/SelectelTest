package analyzer_test

import (
	"testing"

	"github.com/Viurty/SelectelTest/pkg/analyzer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSlog(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, analyzer.Analyzer, "slogtest")
}

func TestZap(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, analyzer.Analyzer, "zaptest")
}
