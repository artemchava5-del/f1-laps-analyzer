package analyzer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRenderHTMLReport_ContentAndEscaping(t *testing.T) {
	tmplBytes, err := os.ReadFile(filepath.Join("..", "report.tmpl.html"))
	if err != nil {
		t.Fatalf("не вдалося прочитати report.tmpl.html: %v", err)
	}

	maliciousDriver := `<b>Тест</b> & "дані" <script>document.title='НЕБЕЗПЕЧНО'</script> ` + strings.Repeat("Пілот", 10)
	series, err := NewLapSeries(maliciousDriver, []int{80000, 82000, 84000, 86000, 88000})
	if err != nil {
		t.Fatalf("помилка створення серії: %v", err)
	}

	observed := time.Date(2026, 9, 20, 10, 0, 0, 0, time.UTC)
	generated := time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)

	view := BuildHTMLReportView(series, series.Analyze(), SourceGenerator, "offline", nil, observed, generated)
	htmlBytes, err := RenderHTMLReport(string(tmplBytes), view)
	if err != nil {
		t.Fatalf("помилка рендерингу HTML: %v", err)
	}
	html := string(htmlBytes)

	for _, want := range []string{
		`lang="uk"`,
		"420000",
		"80000",
		"88000",
		"84000.00",
		"2026-09-20T10:00:00Z",
		"2026-09-21T12:00:00Z",
		"Повторюваних значень часу кола в цьому наборі не виявлено.",
		"&lt;b&gt;Тест&lt;/b&gt; &amp; &#34;дані&#34; &lt;script&gt;",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("у згенерованому HTML відсутній очікуваний фрагмент %q", want)
		}
	}

	if strings.Contains(html, "<script>document.title='НЕБЕЗПЕЧНО'</script>") {
		t.Fatal("недовірений тег <script> не було екрановано")
	}
}

func TestRenderHTMLReport_BrokenTemplate(t *testing.T) {
	series, _ := NewLapSeries("Charles Leclerc", []int{70000, 80000, 90000, 100000, 110000})
	view := BuildHTMLReportView(series, series.Analyze(), SourceGenerator, "online", nil, time.Now(), time.Now())

	for _, badTmpl := range []string{"{{", "{{.UnknownField}}"} {
		if _, err := RenderHTMLReport(badTmpl, view); err == nil {
			t.Errorf("очікувалася помилка для пошкодженого шаблону %q", badTmpl)
		}
	}
}
