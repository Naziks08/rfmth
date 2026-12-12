package cli

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/Naziks08/rfmth/analyzer"
	"github.com/Naziks08/rfmth/analyzer/presentation"
)

func runLive(opts analyzeOptions, source GoalSource, stdout, stderr io.Writer) int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(stderr, "Не вдалося запустити локальний перегляд:", err)
		return exitDataErr
	}
	server := http.Server{
		Handler:           liveHandler(opts, source, stdout, stderr),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}
	address := "http://" + listener.Addr().String() + "/"
	fmt.Fprintln(stdout, "Відкрийте у браузері", address)
	fmt.Fprintln(stdout, "F5 — нові матчі. Ctrl+C у терміналі — зупинити перегляд.")
	openInBrowser(address, stdout, stderr)
	if err := server.Serve(listener); err != nil {
		fmt.Fprintln(stderr, "Помилка локального перегляду:", err)
		return exitDataErr
	}
	return exitSuccess
}

func liveHandler(opts analyzeOptions, source GoalSource, stdout, stderr io.Writer) http.Handler {
	// Кілька вкладок використовують спільний генератор і термінал.
	var mu sync.Mutex
	var previous []analyzer.MatchGoals
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodHead {
			return
		}

		mu.Lock()
		defer mu.Unlock()
		view, err := nextView(opts, source, previous)
		var page bytes.Buffer
		if err == nil {
			err = presentation.WriteHTML(&page, view)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			http.Error(w, "Не вдалося створити звіт. Оновіть сторінку або перевірте термінал.", http.StatusInternalServerError)
			return
		}
		previous = view.Report.Goals
		if err := WriteReport(stdout, view.Report); err != nil {
			fmt.Fprintln(stderr, "Помилка виведення:", err)
		}
		if _, err := page.WriteTo(w); err != nil {
			fmt.Fprintln(stderr, "Помилка передавання сторінки:", err)
		}
	})
	return mux
}

func nextView(opts analyzeOptions, source GoalSource, previous []analyzer.MatchGoals) (presentation.HTMLReport, error) {
	// Для п'яти матчів генератор лише перемішує значення, тож ряд може повторитися.
	for attempt := 0; attempt < 8; attempt++ {
		data, err := opts.collect(source)
		if err != nil {
			return presentation.HTMLReport{}, err
		}
		report, err := data.Series.Analyze()
		if err != nil {
			return presentation.HTMLReport{}, err
		}
		if !slices.Equal(previous, report.Goals) {
			return presentation.HTMLReport{
				Report: report, Mode: opts.mode, Live: true,
				AcquiredAt: data.AcquiredAt, CreatedAt: time.Now().UTC(),
			}, nil
		}
	}
	return presentation.HTMLReport{}, fmt.Errorf("генератор кілька разів повернув попередній ряд")
}
