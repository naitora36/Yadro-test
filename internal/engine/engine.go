package engine

import (
	"fmt"
	"sort"
	"telekom-dungeon/internal/config"
	"time"
)

type GameEngine struct {
	Config      config.Config
	Players     map[int]*Player
	ClosingTime time.Time
	OutLogs     []string
}

func NewGameEngine(cfg config.Config) *GameEngine {
	dungeonDuration := time.Duration(cfg.Duration) * time.Hour
	closingTime := cfg.OpenAt.Time.Add(dungeonDuration)

	return &GameEngine{
		Config:      cfg,
		Players:     make(map[int]*Player),
		ClosingTime: closingTime,
		OutLogs:     make([]string, 0),
	}

}
func (e *GameEngine) HandleEvent(event PlayerEvent) {
	timeString := event.TimeOfEvent.Format(time.TimeOnly)
	event.TimeString = timeString
	player, exist := e.Players[event.PlayerID]
	if !exist {
		player = &Player{
			id:             event.PlayerID,
			hp:             100,
			state:          StateUnknown,
			monstersKilled: make(map[int]int),
			clearedFloors:  make(map[int]bool),
			finalStatus:    StatusDisqual,
		}
		e.Players[event.PlayerID] = player
	}

	if event.TimeOfEvent.After(e.ClosingTime) {
		if player.state == StateInDungeon || player.state == StateBossFloor {
			player.state = StateTerminal
			player.finalStatus = StatusFail
			player.totalDungeonTime = e.ClosingTime.Sub(player.dungeonEntryTime)
		}
		return
	}

	if event.ActionID == ActionEnterTheDungeon && event.TimeOfEvent.Before(e.Config.OpenAt.Time) {
		player.state = StateTerminal
		player.finalStatus = StatusDisqual
		e.OutLogs = append(e.OutLogs, fmt.Sprintf("[%v] Player [%d] is disqualified\n", timeString, event.PlayerID))
		return
	}

	allowedEvents, stateExists := ValidTransitions[player.state]

	if player.state == StateTerminal {
		return
	}
	if !allowedEvents[event.ActionID] || !stateExists {
		player.state = StateTerminal
		e.OutLogs = append(e.OutLogs, fmt.Sprintf("[%v] Player [%d] is disqualified\n", timeString, event.PlayerID))
		return
	}

	handler, exists := eventHandlers[event.ActionID]
	if exists {
		handler(player, event, e)
	} else {
		e.OutLogs = append(e.OutLogs, fmt.Sprintf("[%v] Unknown action [%d] from Player [%d]\n", timeString, event.ActionID, event.PlayerID))
	}

}

func (e *GameEngine) FinalRes() {
	for _, player := range e.Players {
		switch player.state {
		case StateInDungeon, StateBossFloor:
			player.state = StateTerminal
			player.finalStatus = StatusFail
			player.totalDungeonTime = e.ClosingTime.Sub(player.dungeonEntryTime)
		case StateRegistered:
			player.state = StateTerminal
			player.finalStatus = StatusDisqual
		}
	}

	e.OutLogs = append(e.OutLogs, "Final report: \n")

	sortedPlayers := make([]*Player, 0, len(e.Players))

	for _, player := range e.Players {
		sortedPlayers = append(sortedPlayers, player)
	}

	sort.Slice(sortedPlayers, func(i, j int) bool {
		return sortedPlayers[i].id < sortedPlayers[j].id
	})

	for _, player := range sortedPlayers {
		var avgFloorTime time.Duration
		if player.clearedCount > 0 {
			avgFloorTime = player.totalFloorTime / time.Duration(player.clearedCount)
		}

		e.OutLogs = append(e.OutLogs, fmt.Sprintf("[%s] %d [%v, %v, %v] HP:%d\n",
			player.finalStatus,
			player.id,
			DurationToTimeOnly(player.totalDungeonTime),
			DurationToTimeOnly(avgFloorTime),
			DurationToTimeOnly(player.bossKillTime),
			player.hp))
	}
}

func DurationToTimeOnly(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}
