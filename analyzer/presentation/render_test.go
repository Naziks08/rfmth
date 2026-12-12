package presentation_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/presentation"
)

func TestWriteReport(t *testing.T) {
	series, err := analyzer.NewMatchSeries("УПЛ", []int{0, 1, 1, 2, 3, 4})
	if err != nil {
		t.Fatalf("NewMatchSeries() error = %v", err)
	}
	report, err := series.Analyze()
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}

	var buf bytes.Buffer
	if err := presentation.WriteReport(&buf, report); err != nil {
		t.Fatalf("WriteReport() error = %v", err)
	}

	out := buf.String()
	expectedSubstrings := []string{
		"варіант 18",
		"Турнір або ліга: УПЛ",
		"Отриманий ряд: [0 1 1 2 3 4] голів",
		"Кількість матчів: 6",
		"Сума голів:       11",
		"Мінімум:          0",
		"Максимум:         4",
		"Середнє:          1.83",
		"без голів                 1",
		"низька результативність   3",
		"середня                   2",
		"висока                    0",
		"1 голів - 2 раз(и)",
	}
	for _, want := range expectedSubstrings {
		if !strings.Contains(out, want) {
			t.Errorf("WriteReport() output missing %q\nGot:\n%s", want, out)
		}
	}
}

func TestWriteReport_NoDuplicatesAndNilWriter(t *testing.T) {
	series, err := analyzer.NewMatchSeries("Ліга", []int{0, 1, 3, 5, 12})
	if err != nil {
		t.Fatalf("NewMatchSeries() error = %v", err)
	}
	report, err := series.Analyze()
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}

	var buf bytes.Buffer
	if err := presentation.WriteReport(&buf, report); err != nil {
		t.Fatalf("WriteReport() error = %v", err)
	}
	if !strings.Contains(buf.String(), "Повторів немає.") {
		t.Errorf("expected 'Повторів немає.' in output, got:\n%s", buf.String())
	}

	if err := presentation.WriteReport(nil, report); err == nil {
		t.Errorf("WriteReport(nil, report) expected error, got nil")
	}
}
