package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ashish0kumar/stormy/internal/weather"
	"github.com/fatih/color"
	"github.com/k0kubun/go-ansi"
	"golang.org/x/term"
)

var version = "dev"

func init() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	go func() {
		stop := <-c
		_, _ = ansi.Print("\x1b[?25h")
		switch stop {
		case os.Interrupt, syscall.SIGTERM:
			_, _ = fmt.Fprintf(
				os.Stderr, "\n\n[%s] Program interrupted. Bye!\n", color.New(color.FgRed).SprintFunc()("x"),
			)
			os.Exit(1)
		case syscall.SIGQUIT:
			fmt.Printf("\n\n[%s] Stopping now, bye!\n", color.New(color.FgGreen).SprintFunc()("✓"))
			os.Exit(0)
		}
	}()
}

func listenForQuit(stop chan struct{}) {
	var shouldExit, shouldInterrupt bool
	// Switch stdin into 'raw' mode
	oldState, errRaw := term.MakeRaw(int(os.Stdin.Fd()))
	if errRaw != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error setting raw mode: %v\n", errRaw)
		return
	}
	defer func(fd int, state *term.State) {
		_ = term.Restore(fd, state)
		if shouldExit {
			_, _ = ansi.Print("\x1b[?25h")
			fmt.Printf("\n\n[%s] Stopping now, bye!\n", color.New(color.FgGreen).SprintFunc()("✓"))
			os.Exit(0)
		}
		if shouldInterrupt {
			_, _ = ansi.Print("\x1b[?25h")
			_, _ = fmt.Fprintf(
				os.Stderr, "\n\n[%s] Program interrupted. Bye!\n", color.New(color.FgRed).SprintFunc()("x"),
			)
			os.Exit(1)
		}
	}(int(os.Stdin.Fd()), oldState)

	buffer := make([]byte, 1)
	for {
		select {
		case <-stop:
			return
		default:
			n, err := os.Stdin.Read(buffer)
			if err != nil || n == 0 {
				continue
			}

			char := buffer[0]
			if char == 'q' || char == 'Q' {
				shouldExit = true
				return
			}
			if char == 3 { // Ctrl+C
				shouldInterrupt = true
				return
			}
		}
	}
}

func main() {
	flags := weather.ParseFlags()

	// Determine language: --lang flag > system autodetect
	// (lang is not used for plot titles anymore, so remove unused code)
	// Установка языка интерфейса: --lang > auto (по системе)
	lang := flags.Lang
	if lang == "" {
		lang = "auto"
	}
	weather.AutoSetLanguage(lang)

	if flags.Version {
		fmt.Printf("stormy version %s\n", version)
		os.Exit(0)
	}

	config := weather.ReadConfig()
	weather.ApplyFlags(&config, flags)

	if flags.ClearCache {
		os.Exit(0)
	}

	if flags.Search != "" {
		if config.ApiKey == "" {
			weather.PrintErrorNetwork()
			os.Exit(1)
		}
		results, err := weather.SearchCities(flags.Search, config.ApiKey)
		if err != nil {
			weather.PrintErrorNetwork()
			os.Exit(1)
		}
		if len(results) == 0 {
			weather.PrintNoData()
			os.Exit(0)
		}
		weather.PrintReady()
		fmt.Println("Matching cities:")
		for _, city := range results {
			line := city.Name
			if city.State != "" {
				line += ", " + city.State
			}
			line += ", " + city.Country
			fmt.Printf("- %s (lat: %.2f, lon: %.2f)\n", line, city.Lat, city.Lon)
		}
		os.Exit(0)
	}

	if config.City == "" {
		weather.PrintLoading()
		city, country, err := weather.GetCityByIP()
		if err != nil {
			weather.PrintErrorNetwork()
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Detected location: %s, %s\n", city, country)
		config.City = city
	}

	if err := weather.ValidateCity(config.City); err != nil {
		weather.PrintErrorNotFound()
		if suggestions := weather.SuggestSimilarCities(config.City); len(suggestions) > 0 {
			fmt.Fprintln(os.Stderr, "Did you mean:")
			for _, suggestion := range suggestions {
				fmt.Fprintf(os.Stderr, "  %s\n", suggestion)
			}
		}
		os.Exit(1)
	}

	if flags.Plot != "" {
		weather.PrintLoading()
		forecast, err := weather.FetchOpenMeteoForecast(config.City)
		if err != nil {
			weather.PrintErrorNetwork()
			os.Exit(1)
		}
		var values []float64
		var unit, title string
		var labels []string
		switch flags.Plot {
		case "temp", "temperature":
			values = forecast.Hourly.Temperature
			unit = "°C"
			title = fmt.Sprintf("Temperature for %s (next 24h)", config.City)
		case "wind":
			values = forecast.Hourly.Wind
			unit = "m/s"
			title = fmt.Sprintf("Wind speed for %s (next 24h)", config.City)
		case "precip":
			values = forecast.Hourly.Precip
			unit = "mm"
			title = fmt.Sprintf("Precipitation for %s (next 24h)", config.City)
		default:
			fmt.Fprintf(os.Stderr, "Unknown plot type: %s\n", flags.Plot)
			os.Exit(1)
		}
		for i := 0; i < len(forecast.Hourly.Time) && i < len(values); i += 3 {
			labels = append(labels, forecast.Hourly.Time[i][11:16])
		}
		var plotVals []float64
		for i := 0; i < len(values); i += 3 {
			plotVals = append(plotVals, values[i])
		}
		weather.PlotASCIIBarChart(title, plotVals, unit, labels, "")
		os.Exit(0)
	}

	fetchAndDisplay(config, false)
}

func fetchAndDisplay(config weather.Config, clearDisplay bool) {
	weatherData, err := weather.FetchWeather(config)
	if err != nil {
		weather.PrintErrorNetwork()
		os.Exit(1)
	}

	if clearDisplay {
		_, _ = ansi.Printf("\x1b[%dA\x1b[J", 7)
	}

	weather.DisplayWeather(weatherData, config)

	if !config.LiveMode {
		return
	}
	if !clearDisplay {
		_, _ = ansi.Print("\x1b[?25l")
	}
	stop := make(chan struct{})
	go listenForQuit(stop)
	time.Sleep(15 * time.Second)
	stop <- struct{}{}
	fetchAndDisplay(config, true)
}
