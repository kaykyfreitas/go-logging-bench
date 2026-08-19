package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type benchMetric struct {
	nsPerOp    float64
	bytesPerOp float64
	allocsPerOp float64
}

type chartSeries struct {
	name  string
	color string
}

var (
	benchLine = regexp.MustCompile(`^Benchmark(\w+)-\d+\s+\d+\s+([\d.]+)\s+ns/op\s+([\d.]+)\s+B/op\s+([\d.]+)\s+allocs/op`)

	libColors = map[string]string{
		"slog":    "#2563eb",
		"zap":     "#ea580c",
		"zerolog": "#15803d",
		"stdlog":  "#6b7280",
	}

	enabledScenarios = []struct {
		key   string
		label string
	}{
		{"Info", "Info"},
		{"InfoWithFields", "Info + campos"},
		{"Error", "Error"},
		{"Contextual", "Contextual"},
	}

	structuredLibs = []chartSeries{
		{name: "slog", color: libColors["slog"]},
		{name: "zap", color: libColors["zap"]},
		{name: "zerolog", color: libColors["zerolog"]},
	}

	allLibs = []chartSeries{
		{name: "stdlog", color: libColors["stdlog"]},
		{name: "slog", color: libColors["slog"]},
		{name: "zap", color: libColors["zap"]},
		{name: "zerolog", color: libColors["zerolog"]},
	}
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fatal(err)
	}

	resultsDir := filepath.Join(root, "results")
	chartsDir := filepath.Join(resultsDir, "charts")
	if err := os.MkdirAll(chartsDir, 0o755); err != nil {
		fatal(err)
	}

	benches, err := parseBenchmarks(filepath.Join(resultsDir, "performance.txt"))
	if err != nil {
		fatal(err)
	}

	if err := writeLatencyEnabled(filepath.Join(chartsDir, "latency-enabled.svg"), benches); err != nil {
		fatal(err)
	}
	if err := writeLatencyDisabled(filepath.Join(chartsDir, "latency-disabled.svg"), benches); err != nil {
		fatal(err)
	}
	if err := writeAllocBytes(filepath.Join(chartsDir, "alloc-bytes.svg"), benches); err != nil {
		fatal(err)
	}
	if err := writeAllocCount(filepath.Join(chartsDir, "alloc-count.svg"), benches); err != nil {
		fatal(err)
	}

	binarySizes, err := parseBinarySizes(filepath.Join(resultsDir, "binary-size.txt"))
	if err == nil && len(binarySizes) > 0 {
		if err := writeSimpleBarChart(
			filepath.Join(chartsDir, "binary-size.svg"),
			"Tamanho do binário por biblioteca",
			"Tamanho (KB)",
			binarySizes,
			allLibs,
		); err != nil {
			fatal(err)
		}
	}

	dockerSizes, err := parseDockerSizes(filepath.Join(resultsDir, "docker-size.txt"))
	if err == nil && len(dockerSizes) > 0 {
		if err := writeSimpleBarChart(
			filepath.Join(chartsDir, "docker-size.svg"),
			"Tamanho da imagem Docker (scratch)",
			"Tamanho (MB)",
			dockerSizes,
			allLibs,
		); err != nil {
			fatal(err)
		}
	}

	fmt.Printf("Charts written to %s\n", chartsDir)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func parseBenchmarks(path string) (map[string]benchMetric, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	type acc struct {
		ns, bytes, allocs []float64
	}
	groups := map[string]*acc{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		m := benchLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := m[1]
		ns, _ := strconv.ParseFloat(m[2], 64)
		bytes, _ := strconv.ParseFloat(m[3], 64)
		allocs, _ := strconv.ParseFloat(m[4], 64)

		if groups[name] == nil {
			groups[name] = &acc{}
		}
		groups[name].ns = append(groups[name].ns, ns)
		groups[name].bytes = append(groups[name].bytes, bytes)
		groups[name].allocs = append(groups[name].allocs, allocs)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	out := make(map[string]benchMetric, len(groups))
	for name, g := range groups {
		out[name] = benchMetric{
			nsPerOp:     avg(g.ns),
			bytesPerOp:  avg(g.bytes),
			allocsPerOp: avg(g.allocs),
		}
	}
	return out, nil
}

func parseBinarySizes(path string) (map[string]float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := map[string]float64{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 4 {
			continue
		}
		lib := fields[0]
		if lib == "Library" || lib == "-------" {
			continue
		}
		kb, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			continue
		}
		out[lib] = kb
	}
	return out, scanner.Err()
}

func parseDockerSizes(path string) (map[string]float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := map[string]float64{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			continue
		}
		lib := fields[0]
		if lib == "Library" || lib == "-------" {
			continue
		}
		mb, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			continue
		}
		out[lib] = mb
	}
	return out, scanner.Err()
}

func avg(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func benchKey(lib, scenario string) string {
	switch lib {
	case "stdlog":
		return "StdLog_" + scenario
	case "slog":
		return "Slog_" + scenario
	case "zap":
		return "Zap_" + scenario
	case "zerolog":
		return "Zerolog_" + scenario
	default:
		return ""
	}
}

func writeLatencyEnabled(path string, benches map[string]benchMetric) error {
	values := map[string]map[string]float64{}
	maxVal := 0.0
	for _, lib := range structuredLibs {
		values[lib.name] = map[string]float64{}
		for _, sc := range enabledScenarios {
			key := benchKey(lib.name, sc.key)
			v := benches[key].nsPerOp / 1000.0 // μs
			values[lib.name][sc.key] = v
			if v > maxVal {
				maxVal = v
			}
		}
	}
	return writeGroupedBarChart(path, groupedChartConfig{
		title:       "Latência — logs habilitados (JSON)",
		subtitle:    "Média de 5 execuções · output para io.Discard · apenas slog, zap e zerolog",
		yLabel:      "Latência (μs/op)",
		scenarios:   enabledScenarios,
		series:      structuredLibs,
		values:      values,
		maxValue:    maxVal,
		formatValue: formatFloat,
	})
}

func writeLatencyDisabled(path string, benches map[string]benchMetric) error {
	scenarios := []struct {
		key   string
		label string
	}{
		{"Disabled", "Nível desabilitado"},
	}
	values := map[string]map[string]float64{}
	maxVal := 0.0
	for _, lib := range structuredLibs {
		key := benchKey(lib.name, "Disabled")
		v := benches[key].nsPerOp
		values[lib.name] = map[string]float64{"Disabled": v}
		if v > maxVal {
			maxVal = v
		}
	}
	return writeGroupedBarChart(path, groupedChartConfig{
		title:       "Latência — log que não emite (nível desabilitado)",
		subtitle:    "Custo de chamar Info quando o nível mínimo é Error · ns/op",
		yLabel:      "Latência (ns/op)",
		scenarios:   scenarios,
		series:      structuredLibs,
		values:      values,
		maxValue:    maxVal,
		formatValue: formatFloat,
	})
}

func writeAllocBytes(path string, benches map[string]benchMetric) error {
	values := map[string]map[string]float64{}
	maxVal := 0.0
	for _, lib := range structuredLibs {
		values[lib.name] = map[string]float64{}
		for _, sc := range enabledScenarios {
			key := benchKey(lib.name, sc.key)
			v := benches[key].bytesPerOp
			values[lib.name][sc.key] = v
			if v > maxVal {
				maxVal = v
			}
		}
	}
	return writeGroupedBarChart(path, groupedChartConfig{
		title:       "Alocação de memória por operação",
		subtitle:    "Bytes alocados por log (B/op) · barra mínima indica zero alocações",
		yLabel:      "Memória (B/op)",
		scenarios:   enabledScenarios,
		series:      structuredLibs,
		values:      values,
		maxValue:    maxVal,
		formatValue: formatFloat,
	})
}

func writeAllocCount(path string, benches map[string]benchMetric) error {
	values := map[string]map[string]float64{}
	maxVal := 0.0
	for _, lib := range structuredLibs {
		values[lib.name] = map[string]float64{}
		for _, sc := range enabledScenarios {
			key := benchKey(lib.name, sc.key)
			v := benches[key].allocsPerOp
			values[lib.name][sc.key] = v
			if v > maxVal {
				maxVal = v
			}
		}
	}
	return writeGroupedBarChart(path, groupedChartConfig{
		title:       "Contagem de alocações por operação",
		subtitle:    "Allocs/op · barra mínima indica zero alocações",
		yLabel:      "Alocações (allocs/op)",
		scenarios:   enabledScenarios,
		series:      structuredLibs,
		values:      values,
		maxValue:    maxVal,
		formatValue: formatFloat,
	})
}

type groupedChartConfig struct {
	title       string
	subtitle    string
	yLabel      string
	scenarios   []struct{ key, label string }
	series      []chartSeries
	values      map[string]map[string]float64
	maxValue    float64
	formatValue func(float64) string
}

const minZeroBarHeight = 8.0

func drawBar(b *strings.Builder, x, barWidth, plotTop, plotH, maxVal, val float64, color string, formatValue func(float64) string) {
	baseline := plotTop + plotH
	barH := 0.0
	if maxVal > 0 {
		barH = (val / maxVal) * plotH
	}

	displayH := barH
	if val == 0 {
		displayH = minZeroBarHeight
	}

	y := baseline - displayH
	cx := x + barWidth/2
	label := formatValue(val)

	if val == 0 {
		b.WriteString(fmt.Sprintf(
			`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="%s" stroke-width="1.5" rx="2"/>`,
			x, y, barWidth, displayH, color, color,
		))
		b.WriteString(fmt.Sprintf(
			`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="10" font-weight="600" fill="%s">%s</text>`,
			cx, y-4, color, label,
		))
		return
	}

	b.WriteString(fmt.Sprintf(
		`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="#374151" stroke-width="0.5" rx="2"/>`,
		x, y, barWidth, displayH, color,
	))

	if barH > 22 {
		b.WriteString(fmt.Sprintf(
			`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="10" font-weight="600" fill="#ffffff">%s</text>`,
			cx, y+14, label,
		))
		return
	}

	b.WriteString(fmt.Sprintf(
		`<text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="10" font-weight="600" fill="%s">%s</text>`,
		cx, y-5, color, label,
	))
}

func writeGroupedBarChart(path string, cfg groupedChartConfig) error {
	const (
		width  = 920
		height = 520
		marginL = 70
		marginR = 30
		marginT = 90
		marginB = 110
	)

	plotW := float64(width - marginL - marginR)
	plotH := float64(height - marginT - marginB)

	groupCount := len(cfg.scenarios)
	seriesCount := len(cfg.series)
	groupGap := 28.0
	barGap := 6.0
	groupWidth := (plotW - groupGap*float64(groupCount-1)) / float64(groupCount)
	barWidth := (groupWidth - barGap*float64(seriesCount-1)) / float64(seriesCount)

	maxVal := cfg.maxValue
	if maxVal <= 0 {
		maxVal = 1
	}
	maxVal *= 1.15

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, width, height, width, height))
	b.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	b.WriteString(fmt.Sprintf(`<text x="%d" y="34" font-family="system-ui,sans-serif" font-size="18" font-weight="600" fill="#111827">%s</text>`, marginL, escapeXML(cfg.title)))
	b.WriteString(fmt.Sprintf(`<text x="%d" y="58" font-family="system-ui,sans-serif" font-size="12" fill="#6b7280">%s</text>`, marginL, escapeXML(cfg.subtitle)))

	// Y axis grid
	gridLines := 5
	for i := 0; i <= gridLines; i++ {
		y := marginT + int(float64(i)*plotH/float64(gridLines))
		val := maxVal * (1 - float64(i)/float64(gridLines))
		b.WriteString(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#e5e7eb" stroke-width="1"/>`, marginL, y, width-marginR, y))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" font-family="system-ui,sans-serif" font-size="11" fill="#6b7280">%s</text>`, marginL-8, y+4, cfg.formatValue(val)))
	}

	b.WriteString(fmt.Sprintf(`<text x="18" y="%d" transform="rotate(-90 18,%d)" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="#374151">%s</text>`, marginT+int(plotH/2), marginT+int(plotH/2), escapeXML(cfg.yLabel)))

	plotTop := float64(marginT)
	for gi, sc := range cfg.scenarios {
		groupX := float64(marginL) + float64(gi)*(groupWidth+groupGap)
		for si, s := range cfg.series {
			val := cfg.values[s.name][sc.key]
			x := groupX + float64(si)*(barWidth+barGap)
			drawBar(&b, x, barWidth, plotTop, plotH, maxVal, val, s.color, cfg.formatValue)
		}
		labelX := groupX + groupWidth/2
		labelY := height - marginB + 28
		b.WriteString(fmt.Sprintf(`<text x="%.2f" y="%d" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="#374151">%s</text>`, labelX, labelY, escapeXML(sc.label)))
	}

	legendY := height - 24
	legendX := marginL
	for _, s := range cfg.series {
		b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="12" height="12" fill="%s" rx="2"/>`, legendX, legendY, s.color))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-family="system-ui,sans-serif" font-size="12" fill="#374151">%s</text>`, legendX+18, legendY+11, escapeXML(s.name)))
		legendX += 90
	}

	b.WriteString(`</svg>`)
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeSimpleBarChart(path, title, yLabel string, values map[string]float64, series []chartSeries) error {
	const (
		width   = 720
		height  = 420
		marginL = 70
		marginR = 30
		marginT = 70
		marginB = 80
	)

	plotW := float64(width - marginL - marginR)
	plotH := float64(height - marginT - marginB)

	maxVal := 0.0
	for _, s := range series {
		if v := values[s.name]; v > maxVal {
			maxVal = v
		}
	}
	if maxVal <= 0 {
		maxVal = 1
	}
	maxVal *= 1.15

	barGap := 24.0
	barWidth := (plotW - barGap*float64(len(series)-1)) / float64(len(series))

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, width, height, width, height))
	b.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	b.WriteString(fmt.Sprintf(`<text x="%d" y="32" font-family="system-ui,sans-serif" font-size="18" font-weight="600" fill="#111827">%s</text>`, marginL, escapeXML(title)))

	gridLines := 5
	for i := 0; i <= gridLines; i++ {
		y := marginT + int(float64(i)*plotH/float64(gridLines))
		val := maxVal * (1 - float64(i)/float64(gridLines))
		b.WriteString(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#e5e7eb" stroke-width="1"/>`, marginL, y, width-marginR, y))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" font-family="system-ui,sans-serif" font-size="11" fill="#6b7280">%s</text>`, marginL-8, y+4, formatFloat(val)))
	}

	b.WriteString(fmt.Sprintf(`<text x="18" y="%d" transform="rotate(-90 18,%d)" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="#374151">%s</text>`, marginT+int(plotH/2), marginT+int(plotH/2), escapeXML(yLabel)))

	plotTop := float64(marginT)
	for i, s := range series {
		val := values[s.name]
		x := float64(marginL) + float64(i)*(barWidth+barGap)
		drawBar(&b, x, barWidth, plotTop, plotH, maxVal, val, s.color, formatFloat)
		labelX := x + barWidth/2
		b.WriteString(fmt.Sprintf(`<text x="%.2f" y="%d" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="#374151">%s</text>`, labelX, height-marginB+28, escapeXML(s.name)))
	}

	b.WriteString(`</svg>`)
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func formatFloat(v float64) string {
	if math.Abs(v) >= 100 {
		return fmt.Sprintf("%.0f", v)
	}
	if math.Abs(v) >= 10 {
		return fmt.Sprintf("%.1f", v)
	}
	return fmt.Sprintf("%.2f", v)
}

func escapeXML(s string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return replacer.Replace(s)
}
