package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

type CustomTime struct {
	time.Time
}

func (c *CustomTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" {
		return nil
	}

	parsedTime, err := time.Parse(time.TimeOnly, s)
	if err != nil {
		return err
	}

	c.Time = parsedTime

	return nil
}

func (c *CustomTime) MarshalJSON() ([]byte, error) {
	if c.Time.IsZero() {
		return nil, nil
	}

	return fmt.Appendf(nil, `"%s"`, c.Time.Format(time.TimeOnly)), nil
}

type Config struct {
	Floors   int        `json:"Floors"`
	Monsters int        `json:"Monsters"`
	OpenAt   CustomTime `json:"OpenAt"`
	Duration int        `json:"Duration"`
}

func GetConfig(configPath string) Config {
	file, err := os.ReadFile(configPath)
	if err != nil {
		slog.Error("error when reading file", "error", err)
		return Config{}
	}

	var cfg Config

	err = json.Unmarshal(file, &cfg)
	if err != nil {
		slog.Error("error when unmarshal json", "error", err)
		return Config{}
	}

	return cfg
}
