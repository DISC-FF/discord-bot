package utils

import (
	"golang.org/x/text/message"
	"strings"
)

type ProgressBar struct {
	current uint64
	total   uint64
	printer *message.Printer
}

func (bar *ProgressBar) String() string {
	percent := (bar.current * 100) / bar.total

	n := (percent * 18) / 100
	done := strings.Repeat("=", int(n-1))
	fill := strings.Repeat("-", int(18-n))

	return bar.printer.Sprintf("%d%% [%s>%s] (%d/%d) ", percent, done, fill, bar.current, bar.total)
}

func NewProgressBar(current uint64, total uint64, printer *message.Printer) *ProgressBar {
	return &ProgressBar{
		current: current,
		total:   total,
		printer: printer,
	}
}
