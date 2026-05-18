package main

import (
	"bufio"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"telekom-dungeon/internal/config"
	"telekom-dungeon/internal/engine"

	"time"
)

func main() {
	var configPath string
	var inputPath string
	flag.StringVar(&configPath, "config", "config.json", "configuration file")
	flag.StringVar(&inputPath, "input", "events", "file with input")
	flag.Parse()

	cfg := config.GetConfig(configPath)

	file, err := os.Open(inputPath)
	if err != nil {
		slog.Error("error when open file", "error", err)
		os.Exit(1)
	}

	defer func() {
		err := file.Close()
		if err != nil {
			slog.Error("error when close file", "error", err)
		}
	}()

	ge := engine.NewGameEngine(cfg)
	input := bufio.NewScanner(file)

	var lastEventTime time.Time
	var dayOffset time.Duration

	for input.Scan() {
		if input.Err() != nil {
			slog.Error("error when processing line", "error", input.Err())
		}

		event, err := parseLine(input.Text())
		if err != nil {
			continue
		}

		event.TimeOfEvent = event.TimeOfEvent.Add(dayOffset)

		if !lastEventTime.IsZero() && event.TimeOfEvent.Before(lastEventTime) {
			dayOffset += 24 * time.Hour
			event.TimeOfEvent = event.TimeOfEvent.Add(24 * time.Hour)
		}
		lastEventTime = event.TimeOfEvent

		ge.HandleEvent(event)
	}
	ge.FinalRes()
	for _, logLine := range ge.OutLogs {
		fmt.Print(logLine)
	}

}

func parseLine(s string) (engine.PlayerEvent, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return engine.PlayerEvent{}, fmt.Errorf("empty line")
	}

	tokens := strings.SplitN(s, " ", 4)

	timeString := tokens[0]
	timeString = timeString[1 : len(timeString)-1]
	t, err := time.Parse(time.TimeOnly, timeString)
	if err != nil {
		slog.Error("error when parse time", "error", err)
		return engine.PlayerEvent{}, err
	}

	PlayerID, err := strconv.Atoi(tokens[1])
	if err != nil {
		slog.Error("error when parse id", "error", err)
		return engine.PlayerEvent{}, err
	}

	ActionID, err := strconv.Atoi(tokens[2])
	if err != nil {
		slog.Error("error when parse id", "error", err)
		return engine.PlayerEvent{}, err
	}

	var extra string
	if len(tokens) == 4 {
		extra = tokens[3]
	}

	pe := engine.PlayerEvent{
		TimeOfEvent: t,
		PlayerID:    PlayerID,
		ActionID:    ActionID,
		Extra:       extra,
	}

	return pe, nil
}
