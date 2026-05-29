package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type WeatherData struct {
	City        string  `json:"city"`
	Temp        float64 `json:"temp"`
	FeelsLike   float64 `json:"feels_like"`
	Humidity    int     `json:"humidity"`
	Pressure    int     `json:"pressure"`
	WindSpeed   float64 `json:"wind_speed"`
	Description string  `json:"description"`
	Timestamp   string  `json:"timestamp"`
}

type WeatherAPIResponse struct {
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
		Pressure  int     `json:"pressure"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
	Name string `json:"name"`
}

const (
	batchSize  = 5
	flushEvery = 10 * time.Second
	apiKeyEnv  = "OWM_API_KEY"
)

var cities = []string{
	"London", "Moscow", "Tokyo", "New York", "Paris",
	"Berlin", "Sydney", "Toronto", "Mumbai", "Cairo",
}

func fetchWeather(city string, apiKey string) (*WeatherData, error) {
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed for %s: %w", city, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error for %s: %s", city, string(body))
	}

	var apiResp WeatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decode failed for %s: %w", city, err)
	}

	desc := ""
	if len(apiResp.Weather) > 0 {
		desc = apiResp.Weather[0].Description
	}

	return &WeatherData{
		City:        apiResp.Name,
		Temp:        apiResp.Main.Temp,
		FeelsLike:   apiResp.Main.FeelsLike,
		Humidity:    apiResp.Main.Humidity,
		Pressure:    apiResp.Main.Pressure,
		WindSpeed:   apiResp.Wind.Speed,
		Description: desc,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func collectWeather(apiKey string) <-chan WeatherData {
	ch := make(chan WeatherData, 100)
	var wg sync.WaitGroup

	for _, city := range cities {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			data, err := fetchWeather(c, apiKey)
			if err != nil {
				log.Printf("[ERROR] %v", err)
				return
			}
			log.Printf("[INFO] Collected weather for %s: %.1f°C", data.City, data.Temp)
			ch <- *data
		}(city)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch
}

func writeBatch(file *os.File, batch []WeatherData) error {
	for _, d := range batch {
		line, err := json.Marshal(d)
		if err != nil {
			return err
		}
		if _, err := file.Write(append(line, '\n')); err != nil {
			return err
		}
	}
	return file.Sync()
}

func main() {
	fmt.Println("=== Weather Data Collector ===")

	apiKey := os.Getenv(apiKeyEnv)
	if apiKey == "" {
		log.Fatal("OWM_API_KEY environment variable not set")
	}

	outputFile := fmt.Sprintf("data/weather_%s.json", time.Now().Format("2006-01-02_150405"))
	f, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Cannot create output file: %v", err)
	}
	defer f.Close()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	weatherCh := collectWeather(apiKey)
	var batch []WeatherData
	ticker := time.NewTicker(flushEvery)
	done := make(chan struct{})

	go func() {
		for {
			select {
			case w, ok := <-weatherCh:
				if !ok {
					if len(batch) > 0 {
						if err := writeBatch(f, batch); err != nil {
							log.Printf("[ERROR] flush on close: %v", err)
						}
					}
					close(done)
					return
				}
				batch = append(batch, w)
				if len(batch) >= batchSize {
					if err := writeBatch(f, batch); err != nil {
						log.Printf("[ERROR] batch write: %v", err)
					}
					log.Printf("[INFO] Flushed batch of %d records", len(batch))
					batch = batch[:0]
				}
			case <-ticker.C:
				if len(batch) > 0 {
					if err := writeBatch(f, batch); err != nil {
						log.Printf("[ERROR] ticker flush: %v", err)
					}
					log.Printf("[INFO] Timer flush: %d records", len(batch))
					batch = batch[:0]
				}
			case sig := <-sigCh:
				log.Printf("[INFO] Received signal: %v. Shutting down...", sig)
				if len(batch) > 0 {
					if err := writeBatch(f, batch); err != nil {
						log.Printf("[ERROR] shutdown flush: %v", err)
					}
					log.Printf("[INFO] Flushed %d remaining records on shutdown", len(batch))
				}
				close(done)
				return
			}
		}
	}()

	<-done
	ticker.Stop()
	fmt.Printf("Data saved to %s\n", outputFile)
}
