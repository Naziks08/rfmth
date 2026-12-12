package cli

import (
	"io"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/presentation"
)

// WriteReport виводить повний звіт у w.
func WriteReport(w io.Writer, report analyzer.MatchReport) error {
	return presentation.WriteReport(w, report)
}

// WriteInteractiveReport виводить стислий звіт для інтерактивного режиму.
func WriteInteractiveReport(w io.Writer, report analyzer.MatchReport) error {
	return presentation.WriteInteractiveReport(w, report)
}
