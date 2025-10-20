package weather

import (
	"fmt"
	"os"
	"strings"
)

func PlotASCIIBarChart(title string, values []float64, unit string, labels []string, lang Lang) {
	if len(values) == 0 {
		fmt.Println(T("No data to plot.", lang))
		return
	}
	max := values[0]
	min := values[0]
	for _, v := range values {
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}
	barChars := []rune("▁▂▃▄▅▆▇█")
	barCount := len(barChars) - 1

	border := strings.Repeat("━", 56)
	fmt.Printf("\n┏%s┓\n", border)
	fmt.Printf("┃  📊 %s\n", title)
	fmt.Printf("┣%s┫\n", border)
	fmt.Printf("┃ %s   │ %s (%s) │ %s\n", T("Time", lang), T("Value", lang), unit, T("ASCII Chart", lang))
	fmt.Printf("┣────────┼───────────────┼──────────────────────────────┫\n")
	for i, v := range values {
		barIdx := int((v - min) / (max - min + 1e-9) * float64(barCount))
		bar := barChars[barIdx]
		label := ""
		if labels != nil && i < len(labels) {
			label = labels[i]
		}
		fmt.Printf("┃ %6s │ %8.2f %3s │ %s\n", label, v, unit, strings.Repeat(string(bar), barIdx+1))
	}
	fmt.Printf("┣%s┫\n", border)
	fmt.Printf("┃ %s: %6.2f %s   %s: %6.2f %s\n", T("Min", lang), min, unit, T("Max", lang), max, unit)
	fmt.Printf("┗%s┛\n", border)
}

type Lang string

const (
	LangEN Lang = "en"
	LangRU Lang = "ru"
)

var i18nTranslations = map[Lang]map[string]string{
	LangEN: {
		"No data to plot.": "No data to plot.",
		"Min":              "Min",
		"Max":              "Max",
		"Time":             "Time",
		"Value":            "Value",
		"ASCII Chart":      "ASCII Chart",
		"City":             "City",
		"Temperature":      "Temperature",
		"Wind":             "Wind",
		"Precipitation":    "Precipitation",
	},
	LangRU: {
		"No data to plot.": "Нет данных для построения графика.",
		"Min":              "Минимум",
		"Max":              "Максимум",
		"Time":             "Время",
		"Value":            "Значение",
		"ASCII Chart":      "ASCII-график",
		"City":             "Город",
		"Temperature":      "Температура",
		"Wind":             "Ветер",
		"Precipitation":    "Осадки",
	},
}

func DetectLang() Lang {
	lang := os.Getenv("LANG")
	if strings.HasPrefix(lang, "ru") {
		return LangRU
	}
	return LangEN
}

func T(key string, lang Lang) string {
	if val, ok := i18nTranslations[lang][key]; ok {
		return val
	}
	return key
}
