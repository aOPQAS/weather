package weather

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
)

var directionSymbols = [...]string{"↑", "↗", "→", "↘", "↓", "↙", "←", "↖"}

var translations = map[string]map[string]string{
	"en": {
		"City":          "City",
		"Weather":       "Weather",
		"Temp":          "Temp",
		"Wind":          "Wind",
		"Humidity":      "Humidity",
		"Precip":        "Precip",
		"ErrorNetwork":  "Network error",
		"ErrorNotFound": "City not found",
		"Usage":         "Usage",
		"Options":       "Available options",
		"Provider":      "Weather provider",
		"Loading":       "Loading...",
		"Ready":         "Ready",
		"NoData":        "No data",
	},
	"ru": {
		"City":          "Город",
		"Weather":       "Погода",
		"Temp":          "Температура",
		"Wind":          "Ветер",
		"Humidity":      "Влажность",
		"Precip":        "Осадки",
		"ErrorNetwork":  "Ошибка сети",
		"ErrorNotFound": "Город не найден",
		"Usage":         "Использование",
		"Options":       "Доступные опции",
		"Provider":      "Провайдер погоды",
		"Loading":       "Загрузка...",
		"Ready":         "Готово",
		"NoData":        "Нет данных",
	},
}

func t(key string) string {
	if val, ok := translations[currentLang][key]; ok {
		return val
	}
	return key
}

var currentLang = "ru"

func SetLanguage(lang string) {
	if _, ok := translations[lang]; ok {
		currentLang = lang
	}
}

func AutoSetLanguage(lang string) {
	if lang == "auto" {
		if l := strings.ToLower(os.Getenv("LANG")); strings.HasPrefix(l, "ru") {
			SetLanguage("ru")
		} else {
			SetLanguage("en")
		}
	} else {
		SetLanguage(lang)
	}
}

func celsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func getUVDescription(uvIndex float64) string {
	switch {
	case uvIndex <= 2:
		return "Low"
	case uvIndex <= 5:
		return "Moderate"
	case uvIndex <= 7:
		return "High"
	case uvIndex <= 10:
		return "Very High"
	default:
		return "Extreme"
	}
}

func DisplayWeather(weather *Weather, config Config) {
	mainWeather := "Unknown"
	description := "unknown"
	if len(weather.Weather) > 0 {
		mainWeather = weather.Weather[0].Main
		description = weather.Weather[0].Description
	}

	windSpeed := weather.Wind.Speed
	temperature := weather.Main.Temp
	feelsLike := weather.Main.FeelsLike
	var tempUnit string

	windSpeedUnits := "m/s"

	if config.Provider == ProviderOpenWeatherMap {
	} else {
		windSpeed /= 3.6
	}

	switch config.Units {
	case UnitImperial:
		tempUnit = "°F"
		temperature = celsiusToFahrenheit(temperature)
		feelsLike = celsiusToFahrenheit(feelsLike)
	default:
		tempUnit = "°C"
	}

	precipMM := weather.Rain.OneHour + weather.Snow.OneHour
	if precipMM == 0 && weather.Pop > 0 {
		precipMM = weather.Pop
	}

	popPercent := 0
	if weather.Pop > 0 {
		popPercent = int(math.Round(weather.Pop * 100))
	}

	labels := []string{}
	values := []string{}

	cityName := weather.Name
	if config.City != "" && cityName == "" {
		cityName = config.City
	}

	if !config.Compact {
		displayWeatherHeader(cityName, weather.Timezone, config)
	}

	if config.ShowCityName && !config.Compact {
		labels = append(labels, t("City"))
		values = append(values, cityName)
	}

	if !config.Compact {
		labels = append(labels, "🌤️  "+t("Weather   "))
		values = append(values, description)

		tempStr := fmt.Sprintf("%.1f%s", temperature, tempUnit)
		if feelsLike != 0 && math.Abs(feelsLike-temperature) > 1 {
			tempStr += fmt.Sprintf(" (feels %.1f%s)", feelsLike, tempUnit)
		}
		labels = append(labels, "🌡️  "+t("Temp      "))
		values = append(values, tempStr)

		windStr := fmt.Sprintf("%.1f %s %s", windSpeed, windSpeedUnits, getWindDirectionSymbol(weather.Wind.Deg))
		if weather.Wind.Gust > 0 && weather.Wind.Gust > windSpeed {
			gustSpeed := weather.Wind.Gust

			if config.Provider == ProviderOpenWeatherMap {
			} else {
				gustSpeed /= 3.6
			}

			windStr += fmt.Sprintf(" (gusts %.1f)", gustSpeed)
		}
		labels = append(labels, "💨 "+t("Wind      "))
		values = append(values, windStr)

		labels = append(labels, "💧 "+t("Humidity  "))
		values = append(values, fmt.Sprintf("%d%%", weather.Main.Humidity))

		precipStr := fmt.Sprintf("%.1f mm", precipMM)
		if weather.Rain.OneHour > 0 && weather.Snow.OneHour > 0 {
			precipStr = fmt.Sprintf("%.1f mm rain, %.1f mm snow", weather.Rain.OneHour, weather.Snow.OneHour)
		} else if weather.Snow.OneHour > 0 {
			precipStr = fmt.Sprintf("%.1f mm snow", weather.Snow.OneHour)
		}
		if popPercent > 0 {
			precipStr += fmt.Sprintf(" | %d%%", popPercent)
		}
		labels = append(labels, "🌧️  "+t("Precip    "))
		values = append(values, precipStr)

		if weather.Main.Pressure > 0 {
			labels = append(labels, "🌀 Pressure  ")
			values = append(values, fmt.Sprintf("%.0f hPa", weather.Main.Pressure))
		}

		if weather.UV.Index > 0 {
			labels = append(labels, "☀️  UV Index  ")
			uvDesc := getUVDescription(weather.UV.Index)
			values = append(values, fmt.Sprintf("%.1f (%s)", weather.UV.Index, uvDesc))
		}

		if weather.Main.Visibility > 0 {
			visKm := weather.Main.Visibility / 1000
			if config.Units == UnitImperial {
				visMiles := visKm * 0.621371
				labels = append(labels, "👁️  Visibility")
				values = append(values, fmt.Sprintf("%.1f mi", visMiles))
			} else {
				labels = append(labels, "👁️  Visibility")
				values = append(values, fmt.Sprintf("%.1f km", visKm))
			}
		}

		displayWeatherArtAligned(mainWeather, labels, values, config)
	} else {
		displayWeatherHeader(cityName, weather.Timezone, config)
		displayWeatherArtCompact(
			mainWeather,
			cityName,
			description,
			temperature,
			tempUnit,
			windSpeed,
			windSpeedUnits,
			weather.Main.Humidity,
			precipMM,
			popPercent,
			config,
		)
	}
}

func getColoredWeatherText(mainWeather, description string) string {
	return color.New(color.Bold, color.FgHiCyan).Sprintf(description)
}

func displayWeatherArtAligned(mainWeather string, labels, values []string, config Config) {
	iconLines := getWeatherIcon(mainWeather, 0, config.UseColors)

	maxLabelLen := 0
	maxValueLen := 0
	for i, label := range labels {
		l := printableWidth(label)
		if l > maxLabelLen {
			maxLabelLen = l
		}
		v := printableWidth(values[i])
		if v > maxValueLen {
			maxValueLen = v
		}
	}
	if maxLabelLen < 14 {
		maxLabelLen = 14
	}
	if maxValueLen < 18 {
		maxValueLen = 18
	}

	coloredValues := make([]string, len(values))
	coloredLabels := make([]string, len(labels))
	for i, value := range values {
		if config.UseColors {
			switch i {
			case 1:
				coloredValues[i] = color.New(color.Bold, color.FgHiYellow).Sprintf(value)
			case 0:
				coloredValues[i] = color.New(color.Bold, color.FgHiCyan).Sprintf(value)
			default:
				coloredValues[i] = color.New(color.FgCyan).Sprintf(value)
			}
			coloredLabels[i] = color.New(color.Bold, color.FgHiWhite).Sprintf(labels[i])
		} else {
			coloredLabels[i] = labels[i]
			coloredValues[i] = value
		}
	}

	textLines := make([]string, len(labels))
	maxTextWidth := 0
	for i := 0; i < len(labels); i++ {
		line := fmt.Sprintf("  %-*s %-*s", maxLabelLen, coloredLabels[i], maxValueLen, coloredValues[i]) // убран разделитель
		w := printableWidth(line)
		if w > maxTextWidth {
			maxTextWidth = w
		}
		textLines[i] = line
	}
	for i := range textLines {
		pad := maxTextWidth - printableWidth(textLines[i])
		if pad > 0 {
			textLines[i] += strings.Repeat(" ", pad)
		}
	}

	iconH := len(iconLines)
	textH := len(textLines)
	maxH := iconH
	if textH > maxH {
		maxH = textH
	}

	iconLinesPadded := make([]string, maxH)
	textLinesPadded := make([]string, maxH)
	for i := 0; i < maxH; i++ {
		if i < iconH {
			iconLinesPadded[i] = iconLines[i]
		} else {
			iconLinesPadded[i] = strings.Repeat(" ", printableWidth(iconLines[0]))
		}
		if i < textH {
			textLinesPadded[i] = textLines[i]
		} else {
			textLinesPadded[i] = strings.Repeat(" ", maxTextWidth)
		}
	}

	for i := 0; i < maxH; i++ {
		fmt.Printf("%s  %s\n", iconLinesPadded[i], textLinesPadded[i])
	}
	fmt.Println()
}

func displayWeatherArtCompact(
	mainWeather, cityName, description string,
	temperature float64, tempUnit string,
	windSpeed float64, windUnit string,
	humidity int, precipMM float64, popPercent int,
	config Config,
) {
	iconLines := getWeatherIcon(mainWeather, 0, config.UseColors)

	if config.UseColors {
		if cityName != "" && config.ShowCityName {
			cityName = color.New(color.Bold, color.FgHiGreen).Sprintf(cityName)
		}
		description = getColoredWeatherText(mainWeather, description)
		temperatureStr := color.New(color.Bold, color.FgHiRed).Sprintf("%.1f%s", temperature, tempUnit)
		windStr := color.New(color.Bold, color.FgHiGreen).Sprintf("%.1f %s", windSpeed, windUnit)
		humidityStr := color.New(color.Bold, color.FgHiCyan).Sprintf("%d%%", humidity)
		precipStr := color.New(color.FgHiBlue).Sprintf("%.1fmm", precipMM) +
			" | " + color.New(color.FgHiCyan).Sprintf("%d%%", popPercent)

		textLines := []string{}
		textLines = append(textLines, "")
		if cityName != "" && config.ShowCityName {
			textLines = append(textLines, cityName)
		}
		textLines = append(
			textLines,
			description,
			temperatureStr,
			windStr,
			humidityStr,
			precipStr,
		)
		textLines = append(textLines, "")

		for i := 0; i < len(iconLines); i++ {
			line := ""
			if i < len(textLines) {
				line = textLines[i]
			}
			pad := 70 - printableWidth(iconLines[i]+"  "+line)
			if pad < 0 {
				pad = 0
			}
			fmt.Printf(
				color.CyanString("┃ ")+"%s  %s%s"+color.CyanString(" ┃\n"),
				iconLines[i], line, strings.Repeat(" ", pad),
			)
		}
		fmt.Println(color.CyanString("┗" + strings.Repeat("━", 70) + "┛"))
		fmt.Println()
	} else {
		textLines := []string{}
		textLines = append(textLines, "")
		if cityName != "" && config.ShowCityName {
			textLines = append(textLines, cityName)
		}
		textLines = append(
			textLines,
			description,
			fmt.Sprintf("%.1f%s", temperature, tempUnit),
			fmt.Sprintf("%.1f %s", windSpeed, windUnit),
			fmt.Sprintf("%d%%", humidity),
			fmt.Sprintf("%.1fmm | %d%%", precipMM, popPercent),
		)
		textLines = append(textLines, "")

		for i := 0; i < len(iconLines); i++ {
			line := ""
			if i < len(textLines) {
				line = textLines[i]
			}
			fmt.Printf(
				color.CyanString("┃ ")+"%s  %s"+color.CyanString(" ┃\n"),
				iconLines[i], line,
			)
		}
		fmt.Println(color.CyanString("┗" + strings.Repeat("━", 70) + "┛"))
		fmt.Println()
	}
}

func displayWeatherHeader(cityName string, timezone string, config Config) {
	var currentTime time.Time

	if timezone != "" {
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			currentTime = time.Now()
		} else {
			currentTime = time.Now().In(loc)
		}
	} else {
		currentTime = time.Now()
	}

	headerLine := color.CyanString("┏" + strings.Repeat("━", 70) + "┓")
	footerLine := color.CyanString("┗" + strings.Repeat("━", 70) + "┛")

	locationStr := color.New(color.Bold, color.FgHiRed).Sprintf("📍 %s", cityName)
	var timeStr string
	if timezone != "" {
		timeStr = color.New(color.Bold, color.FgHiWhite).Sprintf(
			"🕐 %s", currentTime.Format("15:04, 2 Jan 2006 MST"),
		)
	} else {
		timeStr = color.New(color.Bold, color.FgHiWhite).Sprintf(
			"🕐 %s", currentTime.Format("15:04, 2 Jan 2006"),
		)
	}

	totalWidth := 70
	locationLen := printableWidth(locationStr)
	timeLen := printableWidth(timeStr)
	spacesNeeded := totalWidth - locationLen - timeLen
	if spacesNeeded < 1 {
		spacesNeeded = 1
	}

	headerContent := locationStr + strings.Repeat(" ", spacesNeeded) + timeStr
	fmt.Println(headerLine)
	fmt.Printf("%s%s%s\n", color.CyanString("┃ "), headerContent, color.CyanString("   ┃"))
	fmt.Println(footerLine)
	fmt.Println()
}

func stripAnsi(str string) string {
	plain := ""
	inSeq := false
	for i := 0; i < len(str); i++ {
		if str[i] == '\x1b' {
			inSeq = true
		} else if inSeq && str[i] == 'm' {
			inSeq = false
			continue
		}
		if !inSeq {
			plain += string(str[i])
		}
	}
	return plain
}

func printableWidth(str string) int {
	plain := stripAnsi(str)
	width := 0
	for _, r := range plain {
		switch {
		case r >= 0x1F300 && r <= 0x1FAFF:
			width += 2
		case r == '\t':
			width += 4
		default:
			width++
		}
	}
	return width
}

// Пример использования локализации для ошибок, help и статусов
func PrintErrorNetwork() {
	fmt.Println(color.New(color.FgRed).Sprintf(t("ErrorNetwork")))
}

func PrintErrorNotFound() {
	fmt.Println(color.New(color.FgRed).Sprintf(t("ErrorNotFound")))
}

func PrintUsage() {
	fmt.Println(color.New(color.FgHiWhite).Sprintf(t("Usage") + ": stormy [options]"))
	fmt.Println(color.New(color.FgHiWhite).Sprintf(t("Options") + ": --city, --lang, --provider, ..."))
}

func PrintProviderInfo() {
	fmt.Println(color.New(color.FgHiCyan).Sprintf(t("Provider") + ": OpenWeatherMap, ..."))
}

func PrintLoading() {
	fmt.Println(color.New(color.FgHiYellow).Sprintf(t("Loading")))
}

func PrintReady() {
	fmt.Println(color.New(color.FgHiGreen).Sprintf(t("Ready")))
}

func PrintNoData() {
	fmt.Println(color.New(color.FgHiRed).Sprintf(t("NoData")))
}
