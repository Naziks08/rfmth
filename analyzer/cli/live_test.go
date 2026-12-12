package cli

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type sequenceSource struct {
	stubGoalSource
	sets [][]int
}

func (s *sequenceSource) Generate(count int, competition string) ([]int, error) {
	if len(s.sets) == 0 {
		return nil, fmt.Errorf("набори вичерпано")
	}
	s.values, s.sets = s.sets[0], s.sets[1:]
	return s.stubGoalSource.Generate(count, competition)
}

func TestLiveRefresh(t *testing.T) {
	t.Chdir(t.TempDir())
	var out, diag bytes.Buffer
	opts := analyzeOptions{mode: "online", count: 6, subject: "Кубок <A>"}
	first := []int{0, 2, 4, 7, 2, 1}
	second := []int{2, 7, 0, 4, 2, 9}
	source := &sequenceSource{sets: [][]int{first, first, second}}
	handler := liveHandler(opts, source, &out, &diag)
	for _, req := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/favicon.ico", 404}, {"GET", "/dataset.json", 404},
		{"POST", "/", 405}, {"HEAD", "/", 200},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(req.method, req.path, nil))
		if w.Code != req.code || out.Len() != 0 || len(source.sets) != 3 {
			t.Fatalf("%s %s: %d, stdout=%s", req.method, req.path, w.Code, out.String())
		}
	}
	for _, tc := range []struct {
		goals []int
		sum   int
	}{
		{first, 16}, {second, 24},
	} {
		out.Reset()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || diag.Len() != 0 {
			t.Fatalf("status %d, headers=%v, stderr=%q", w.Code, w.Header(), &diag)
		}
		if !strings.Contains(out.String(), fmt.Sprint(tc.goals)) || source.calledSeed || source.calledSubj != opts.subject {
			t.Fatalf("stdout=%s, source=%+v", &out, source)
		}
		for _, want := range []string{"Нові матчі", "Кубок &lt;A&gt;", fmt.Sprintf("Усього голів</dt><dd>%d</dd>", tc.sum)} {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("у HTML бракує %q", want)
			}
		}
	}
	files, err := os.ReadDir(".")
	if err != nil || len(files) != 0 {
		t.Fatalf("режим live створив файли: %v, %v", files, err)
	}
}

func TestLiveGeneratorError(t *testing.T) {
	var out, diag bytes.Buffer
	opts := analyzeOptions{mode: "online", count: 5, subject: "УПЛ"}
	source := &stubGoalSource{values: []int{2, 5, 13, 3, 2}}
	w := httptest.NewRecorder()
	liveHandler(opts, source, &out, &diag).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || out.Len() != 0 || !strings.Contains(diag.String(), "0..12") {
		t.Fatalf("status=%d, stdout=%s, stderr=%s", w.Code, &out, &diag)
	}
}

func TestLiveFlags(t *testing.T) {
	code, out, diag := runFiles([]string{"--", "live", "-h"}, nil)
	if code != 0 || !strings.Contains(out, "F5") || diag != "" {
		t.Fatalf("live -h: %d %s %s", code, out, diag)
	}
	for _, arg := range []string{"--seed=42", "--mode=offline", "--save=f.json", "--input=f.json", "--report=f.html", "--count=4", "--subject= "} {
		code, out, diag := runFiles([]string{"live", arg}, nil)
		if code != 2 || out != "" || diag == "" {
			t.Errorf("live %s: %d %s %s", arg, code, out, diag)
		}
	}
}
