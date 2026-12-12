package dataset

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Naziks08/rfmth/analyzer"
)

const validJSON = `{"schema_version":1,"variant":18,"competition":"УПЛ","unit":"goals","origin":"generator","acquired_at":"2026-12-01T13:15:00+02:00","goals":[0,2,4,2,7]}`

func TestStrictDecode(t *testing.T) {
	for _, tc := range []struct{ name, doc string }{
		{"empty", ""}, {"broken", "{"}, {"too large", validJSON + strings.Repeat(" ", MaxBytes)},
		{"incorrect field casing", strings.Replace(validJSON, "competition", "Competition", 1)},
		{"duplicate field", strings.Replace(validJSON, "{", `{"variant":18,`, 1)},
		{"second document", validJSON + " {}"}, {"suffix", validJSON + " text"},
		{"unknown field", strings.Replace(validJSON, "{", `{"other":0,`, 1)},
		{"schema", strings.Replace(validJSON, `"schema_version":1`, `"schema_version":2`, 1)},
		{"wrong variant", strings.Replace(validJSON, ":18", ":17", 1)},
		{"missing metadata", strings.Replace(validJSON, `"unit":"goals",`, "", 1)},
		{"invalid source", strings.Replace(validJSON, "generator", "offline", 1)},
		{"zone missing", strings.Replace(validJSON, "+02:00", "", 1)},
		{"blank name", strings.Replace(validJSON, "УПЛ", " ", 1)},
		{"null match", strings.Replace(validJSON, "[0", "[null", 1)},
		{"string match", strings.Replace(validJSON, "[0", `["0"`, 1)},
		{"wrong range", strings.Replace(validJSON, "[0", "[13", 1)},
		{"short", strings.Replace(validJSON, "0,2,4,2,7", "0,2,4,2", 1)},
		{"long", strings.Replace(validJSON, "0,2,4,2,7", strings.Repeat("1,", 100)+"1", 1)},
		{"null seed", strings.Replace(validJSON, "{", `{"seed":null,`, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Decode(strings.NewReader(tc.doc)); err == nil {
				t.Fatal("очікувалася помилка")
			}
		})
	}
	exact := validJSON + strings.Repeat(" ", MaxBytes-len(validJSON))
	if _, err := Decode(strings.NewReader(exact)); err != nil {
		t.Fatal(err)
	}
}

func TestRoundTrip(t *testing.T) {
	zero := int64(0)
	for _, n := range []int{5, 100} {
		for _, seed := range []*int64{nil, &zero} {
			values := make([]int, n)
			for i := range values {
				values[i] = i % 13
			}
			series, err := analyzer.NewMatchSeries("Кубок України", values)
			if err != nil {
				t.Fatal(err)
			}
			acquired := time.Date(2026, 12, 1, 12, 0, 0, 120, time.FixedZone("EET", 7200))
			original := Dataset{Series: series, AcquiredAt: acquired, Seed: seed}
			b, err := original.JSON()
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(b, []byte(`"seed"`)) != (seed != nil) {
				t.Fatalf("неправильна присутність seed: %s", b)
			}
			got, err := Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			a, err := original.Series.Analyze()
			if err != nil {
				t.Fatal(err)
			}
			c, err := got.Series.Analyze()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, c) || !reflect.DeepEqual(seed, got.Seed) || got.AcquiredAt.Format(time.RFC3339Nano) != acquired.Format(time.RFC3339Nano) {
				t.Fatal("втрачено дані або метадані")
			}
		}
	}
}

func TestNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "матчі.json")
	if err := WriteNew(path, []byte(validJSON)); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(path, []byte("заміна")); err == nil {
		t.Fatal("очікувалася відмова перезапису")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != validJSON {
		t.Fatalf("вміст змінився: %s, %v", b, err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(filepath.Dir(path)); err == nil {
		t.Fatal("прочитано каталог як JSON")
	}
}
