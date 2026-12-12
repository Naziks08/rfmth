// Package dataset зберігає та відновлює первинні результати футбольних матчів.
package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
	"unicode/utf8"

	"github.com/Naziks08/rfmth/analyzer"
)

const MaxBytes = 1 << 20

type Dataset struct {
	Series     analyzer.MatchSeries
	AcquiredAt time.Time
	Seed       *int64
}

type record struct {
	Version     int             `json:"schema_version"`
	Variant     int             `json:"variant"`
	Competition string          `json:"competition"`
	Unit        string          `json:"unit"`
	Origin      string          `json:"origin"`
	AcquiredAt  string          `json:"acquired_at"`
	Seed        json.RawMessage `json:"seed,omitempty"`
	Goals       json.RawMessage `json:"goals"`
}

// JSON формує повний документ перед відкриттям вихідного файла.
func (d Dataset) JSON() ([]byte, error) {
	if err := d.Series.Validate(); err != nil {
		return nil, err
	}
	if d.AcquiredAt.IsZero() {
		return nil, errors.New("відсутній час отримання")
	}
	values, err := json.Marshal(d.Series.Goals())
	if err != nil {
		return nil, err
	}
	doc := record{Version: 1, Variant: 18, Competition: d.Series.Competition(), Unit: "goals", Origin: "generator", AcquiredAt: d.AcquiredAt.Format(time.RFC3339Nano), Goals: values}
	if d.Seed != nil {
		doc.Seed, err = json.Marshal(*d.Seed)
		if err != nil {
			return nil, err
		}
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func Load(path string) (Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, err
	}
	defer f.Close()
	data, err := Decode(f)
	if err != nil {
		return Dataset{}, fmt.Errorf("читання %q: %w", path, err)
	}
	return data, nil
}

func Decode(r io.Reader) (Dataset, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Dataset{}, err
	}
	if len(b) > MaxBytes {
		return Dataset{}, errors.New("JSON перевищує межу 1 MiB")
	}
	if !utf8.Valid(b) {
		return Dataset{}, errors.New("JSON має бути в UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	doc, err := readRecord(dec)
	if err != nil {
		return Dataset{}, err
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return Dataset{}, errors.New("очікується один JSON-документ")
	}
	if doc.Version != 1 || doc.Variant != 18 || doc.Unit != "goals" || doc.Origin != "generator" {
		return Dataset{}, errors.New("некоректна версія схеми, варіант, одиниця або походження набору")
	}
	acquired, err := time.Parse(time.RFC3339, doc.AcquiredAt)
	if err != nil || acquired.IsZero() {
		return Dataset{}, errors.New("acquired_at має бути часом RFC 3339 з часовим поясом")
	}
	var seed *int64
	if doc.Seed != nil {
		if err := json.Unmarshal(doc.Seed, &seed); err != nil || seed == nil {
			return Dataset{}, errors.New("seed має бути цілим числом int64")
		}
	}
	// Вказівники дають змогу відрізнити null від справжнього матчу з нулем голів.
	var entries []*int
	if err := json.Unmarshal(doc.Goals, &entries); err != nil {
		return Dataset{}, fmt.Errorf("поле goals: %w", err)
	}
	if err := analyzer.ValidateCount(len(entries)); err != nil {
		return Dataset{}, err
	}
	goals := make([]int, len(entries))
	for i, v := range entries {
		if v == nil {
			return Dataset{}, fmt.Errorf("матч %d: очікується ціле число", i+1)
		}
		goals[i] = *v
	}
	series, err := analyzer.NewMatchSeries(doc.Competition, goals)
	if err != nil {
		return Dataset{}, err
	}
	return Dataset{Series: series, AcquiredAt: acquired, Seed: seed}, nil
}

// readRecord перевіряє точне написання та одноразову присутність кожного поля.
func readRecord(dec *json.Decoder) (record, error) {
	var doc record
	first, err := dec.Token()
	if err != nil {
		return doc, err
	}
	if first != json.Delim('{') {
		return doc, errors.New("очікується JSON-об’єкт")
	}
	fields := map[string]any{
		"schema_version": &doc.Version, "variant": &doc.Variant,
		"competition": &doc.Competition, "unit": &doc.Unit, "origin": &doc.Origin,
		"acquired_at": &doc.AcquiredAt, "seed": &doc.Seed, "goals": &doc.Goals,
	}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return doc, err
		}
		key, ok := token.(string)
		target, found := fields[key]
		if !ok || !found {
			return doc, fmt.Errorf("невідоме або повторене поле %q", key)
		}
		if err := dec.Decode(target); err != nil {
			return doc, fmt.Errorf("поле %s: %w", key, err)
		}
		delete(fields, key)
	}
	if _, err := dec.Token(); err != nil {
		return doc, err
	}
	delete(fields, "seed")
	for key := range fields {
		return doc, fmt.Errorf("відсутнє обов’язкове поле %s", key)
	}
	return doc, nil
}
