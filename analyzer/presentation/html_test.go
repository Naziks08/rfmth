package presentation

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Naziks08/rfmth/analyzer"
)

func TestHTMLContent(t *testing.T) {
	name := strings.Repeat("К", 70) + " <b>Кубок</b> & ліга"
	series, err := analyzer.NewMatchSeries(name, []int{0, 1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	report, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	acquired := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	view := HTMLReport{Report: report, Mode: "offline", AcquiredAt: acquired, CreatedAt: acquired.Add(time.Hour)}
	var b bytes.Buffer
	if err := WriteHTML(&b, view); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"&lt;b&gt;Кубок&lt;/b&gt; &amp; ліга", "Повторів немає.", "2.00", "висока", "2026-12-01T08:00:00Z", "2026-12-01T09:00:00Z", ">offline<", `lang="uk"`} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("відсутнє %q", want)
		}
	}
	if strings.Contains(b.String(), "<b>Кубок</b>") {
		t.Error("назва турніру витлумачена як розмітка")
	}
	for _, src := range []string{"{{", "{{.UnknownField}}"} {
		b.Reset()
		if err := renderHTML(&b, src, view); err == nil {
			t.Errorf("прийнято неправильний шаблон %q", src)
		}
	}
}
