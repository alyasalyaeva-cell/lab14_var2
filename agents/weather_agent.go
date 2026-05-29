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

type WeatherMetric struct {
	City        string  `json:"city"`
	Temp        float64 `json:"temp"`
	FeelsLike   float64 `json:"feels_like"`
	Humidity    int     `json:"humidity"`
	Pressure    int     `json:"pressure"`
	WindSpeed   float64 `json:"wind_speed"`
	Description string  `json:"description"`
	Timestamp   string  `json:"timestamp"`
	AgentID     string  `json:"agent_id"`
}

func fetchCityWeather(city, apiKey string) (*WeatherMetric, error) {
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var raw struct {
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

	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	desc := ""
	if len(raw.Weather) > 0 {
		desc = raw.Weather[0].Description
	}

	return &WeatherMetric{
		City:        raw.Name,
		Temp:        raw.Main.Temp,
		FeelsLike:   raw.Main.FeelsLike,
		Humidity:    raw.Main.Humidity,
		Pressure:    raw.Main.Pressure,
		WindSpeed:   raw.Wind.Speed,
		Description: desc,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		AgentID:     os.Getenv("AGENT_ID"),
	}, nil
}

func main() {
	agentID := os.Getenv("AGENT_ID")
	if agentID == "" {
		agentID = "weather-agent"
	}
	apiKey := os.Getenv("OWM_API_KEY")
	if apiKey == "" {
		log.Fatal("OWM_API_KEY not set")
	}

	cities := []string{
		"London", "Moscow", "Tokyo", "New York", "Paris",
		"Berlin", "Sydney", "Toronto", "Mumbai", "Cairo",
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ch := make(chan WeatherMetric, 50)
	var wg sync.WaitGroup

	for _, city := range cities {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			m, err := fetchCityWeather(c, apiKey)
			if err != nil {
				log.Printf("[%s] ERROR: %v", agentID, err)
				return
			}
			ch <- *m
		}(city)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var batch []WeatherMetric
	ticker := time.NewTicker(5 * time.Second)

	f, err := os.Create(fmt.Sprintf("/app/data/weather_%s.json", time.Now().Format("150405")))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	done := make(chan struct{})
	go func() {
		for {
			select {
			case m, ok := <-ch:
				if !ok {
					goto flush
				}
				batch = append(batch, m)
				if len(batch) >= 5 {
					for _, item := range batch {
						data, _ := json.Marshal(item)
						f.Write(append(data, '\n'))
					}
					batch = batch[:0]
				}
			case <-ticker.C:
				if len(batch) > 0 {
					for _, item := range batch {
						data, _ := json.Marshal(item)
						f.Write(append(data, '\n'))
					}
					batch = batch[:0]
				}
			case <-sigCh:
				log.Printf("[%s] shutting down", agentID)
				goto flush
			}
		}
	flush:
		if len(batch) > 0 {
			for _, item := range batch {
				data, _ := json.Marshal(item)
				f.Write(append(data, '\n'))
			}
		}
		f.Sync()
		close(done)
	}()

	<-done
	ticker.Stop()
	log.Printf("[%s] completed", agentID)
}
