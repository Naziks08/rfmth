package cli

import (
	"bytes"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/dataset"
	"github.com/Naziks08/rfmth/analyzer/presentation"
)

type analyzeOptions struct {
	mode, subject, input, save, report string
	count                              int
	seed                               int64
	seeded                             bool
}

func (o *analyzeOptions) flags(fs *flag.FlagSet) {
	if fs.Name() == "new" || fs.Name() == "live" {
		o.mode = "online"
		fs.IntVar(&o.count, "count", 12, "кількість матчів")
		fs.StringVar(&o.subject, "subject", "Кубок України", "турнір або ліга")
		return
	}
	fs.StringVar(&o.mode, "mode", "online", "online або offline")
	fs.IntVar(&o.count, "count", 0, "кількість матчів")
	fs.StringVar(&o.subject, "subject", "", "турнір або ліга")
	fs.Int64Var(&o.seed, "seed", 0, "значення для повторюваної генерації")
	fs.StringVar(&o.input, "input", "dataset.json", "вхідний JSON")
	fs.StringVar(&o.save, "save", "", "новий JSON")
	fs.StringVar(&o.report, "report", "", "новий HTML")
}

func (o *analyzeOptions) validate(fs *flag.FlagSet) error {
	present := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { present[f.Name] = true })
	for _, name := range []string{"input", "save", "report"} {
		if present[name] && strings.TrimSpace(fs.Lookup(name).Value.String()) == "" {
			return fmt.Errorf("порожній шлях --%s", name)
		}
	}
	switch o.mode {
	case "offline":
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if present[name] {
				return fmt.Errorf("--%s заборонено в режимі offline", name)
			}
		}
	case "online":
		if present["input"] {
			return fmt.Errorf("--input заборонено в режимі online")
		}
		if fs.Name() == "analyze" && !present["count"] {
			return fmt.Errorf("обов'язковий прапорець --count не задано (дозволено від 5 до 100)")
		}
		if err := analyzer.ValidateCount(o.count); err != nil {
			return err
		}
		if fs.Name() == "analyze" && !present["subject"] {
			return fmt.Errorf("обов'язковий прапорець --subject не задано")
		}
		cleaned, err := analyzer.ValidateCompetition(o.subject)
		if err != nil {
			return err
		}
		o.subject = cleaned
		o.seeded = present["seed"]
	default:
		return fmt.Errorf("невідомий режим %q", o.mode)
	}
	if o.save != "" && o.report != "" {
		same, err := dataset.SamePath(o.save, o.report)
		if err != nil {
			return err
		}
		if same {
			return fmt.Errorf("--save і --report мають вказувати різні шляхи")
		}
	}
	return nil
}

func (o analyzeOptions) collect(source GoalSource) (dataset.Dataset, error) {
	if o.mode == "offline" {
		return dataset.Load(o.input)
	}
	var seed *int64
	if o.seeded {
		seed = &o.seed
	}
	return generateDataset(source, o.count, o.subject, seed)
}

func (o analyzeOptions) writeFiles(data dataset.Dataset, report analyzer.MatchReport) error {
	var raw []byte
	var html bytes.Buffer
	var err error
	if o.save != "" {
		raw, err = data.JSON()
		if err != nil {
			return fmt.Errorf("підготовка JSON: %w", err)
		}
	}
	if o.report != "" {
		err = presentation.WriteHTML(&html, presentation.HTMLReport{Report: report, Mode: o.mode, AcquiredAt: data.AcquiredAt, CreatedAt: time.Now().UTC()})
		if err != nil {
			return fmt.Errorf("підготовка HTML: %w", err)
		}
	}
	if o.save != "" {
		if err := dataset.WriteNew(o.save, raw); err != nil {
			return fmt.Errorf("запис JSON: %w", err)
		}
	}
	if o.report != "" {
		if err := dataset.WriteNew(o.report, html.Bytes()); err != nil {
			if o.save != "" {
				return fmt.Errorf("JSON уже збережено у %q; запис HTML: %w", o.save, err)
			}
			return fmt.Errorf("запис HTML: %w", err)
		}
	}
	return nil
}
