package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runFiles(args []string, source GoalSource) (int, string, string) {
	var out, diag bytes.Buffer
	code := Run(args, strings.NewReader(""), &out, &diag, source)
	return code, out.String(), diag.String()
}

func TestBothModes(t *testing.T) {
	t.Chdir(t.TempDir())
	source := &stubGoalSource{values: []int{0, 2, 4, 2, 7}}
	code, online, diag := runFiles([]string{"analyze", "--count=5", "--subject=УПЛ", "--seed=0", "--save=dataset.json", "--report=online.html"}, source)
	if code != 0 || diag != "" || !source.calledSeed {
		t.Fatalf("online: %d %s", code, diag)
	}
	unused := &stubGoalSource{}
	for _, args := range [][]string{{"analyze", "--mode=offline", "--report=offline.html"}, {"analyze", "--mode=offline", "--input=dataset.json"}} {
		code, off, diag := runFiles(args, unused)
		if code != 0 || diag != "" || off != online || unused.calledCount != 0 {
			t.Fatalf("offline: %d %q %q, generator count %d", code, off, diag, unused.calledCount)
		}
	}
	for _, mode := range []string{"online", "offline"} {
		b, err := os.ReadFile(mode + ".html")
		if err != nil || !strings.Contains(string(b), ">"+mode+"<") || !strings.Contains(string(b), "УПЛ") {
			t.Fatalf("HTML %s: %v", mode, err)
		}
	}
}

func TestFileFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, extra := range [][]string{
		{"--mode=other"}, {"--mode="}, {"--count=5", "--subject=УПЛ", "--input=x"},
		{"--mode=offline", "--count=0"}, {"--mode=offline", "--subject="}, {"--mode=offline", "--seed=0"},
		{"--mode=offline", "--save=x"}, {"--mode=offline", "--input= "}, {"--report="},
		{"--count=5", "--subject=УПЛ", "--save=x", "--report=./x"},
	} {
		code, out, diag := runFiles(append([]string{"analyze"}, extra...), nil)
		if code != 2 || out != "" || diag == "" {
			t.Errorf("%v: %d %q %q", extra, code, out, diag)
		}
	}
	names, err := os.ReadDir(".")
	if err != nil || len(names) != 0 {
		t.Fatal("помилки CLI створили файли", names, err)
	}
}

func TestFileErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("existing", []byte("до запуску"), 0600); err != nil {
		t.Fatal(err)
	}
	cases := [][]string{
		{"--mode=offline", "--input=missing"}, {"--mode=offline", "--input=existing"},
		{"--mode=offline", "--input=."}, {"--count=5", "--subject=УПЛ", "--save=existing"},
		{"--count=5", "--subject=УПЛ", "--report=" + filepath.Join("missing", "report.html")},
	}
	for _, extra := range cases {
		code, out, diag := runFiles(append([]string{"analyze"}, extra...), &stubGoalSource{values: []int{0, 1, 2, 3, 4}})
		if code != 1 || out != "" || diag == "" {
			t.Errorf("%v: %d %q %q", extra, code, out, diag)
		}
	}
	code, out, diag := runFiles([]string{"analyze", "--count=5", "--subject=УПЛ", "--save=kept.json", "--report=existing"}, &stubGoalSource{values: []int{0, 2, 4, 2, 7}})
	if code != 1 || out != "" || !strings.Contains(diag, "уже збережено") || !strings.Contains(diag, "kept.json") {
		t.Fatalf("частковий запис: %d %q %q", code, out, diag)
	}
	b, err := os.ReadFile("existing")
	if err != nil || string(b) != "до запуску" {
		t.Fatalf("вихід пошкоджено: %s %v", b, err)
	}
	before, err := os.ReadFile("kept.json")
	if err != nil {
		t.Fatal(err)
	}
	code, _, _ = runFiles([]string{"analyze", "--mode=offline", "--input=kept.json", "--report=kept.json"}, nil)
	after, err := os.ReadFile("kept.json")
	if err != nil || code != 1 || !bytes.Equal(before, after) {
		t.Fatal("вхідний файл пошкоджено")
	}
	if _, err := os.Stat("missing"); !os.IsNotExist(err) {
		t.Fatal("неочікуваний каталог виходу", err)
	}
}
