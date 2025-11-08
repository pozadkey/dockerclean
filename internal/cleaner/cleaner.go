package cleaner

import (
	"github.com/pozadkey/dockerclean/internal/analyzer"
)

type Cleaner struct{}

func NewCleaner() *Cleaner {
	return &Cleaner{}
}

func (c *Cleaner) SafePrune() bool {
	report, err := analyzer.AnalyzeDocker()
	if err != nil {
		return false
	}
	hasResources := report.Images > 0 || report.Containers > 0 || report.Volumes > 0
	return hasResources
}

func (c *Cleaner) Prune() bool {
	report, err := analyzer.AnalyzeDocker()
	if err != nil {
		return false
	}
	hasResources := report.Images > 0 || report.Containers > 0 || report.Volumes > 0
	return hasResources
}
