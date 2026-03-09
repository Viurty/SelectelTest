package golangci

import (
	"github.com/Viurty/SelectelTest/pkg/analyzer"
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("loglint", New)
}

type settings struct {
	SensitiveKeywords []string `mapstructure:"sensitive-keywords" json:"sensitive-keywords" yaml:"sensitive-keywords"`
}

type plugin struct{}

func New(rawSettings any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[settings](rawSettings)
	if err != nil {
		return nil, err
	}

	if len(s.SensitiveKeywords) > 0 {
		analyzer.SetSensitiveKeywords(s.SensitiveKeywords)
	}

	return &plugin{}, nil
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.Analyzer}, nil
}

func (p *plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
