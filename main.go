package main

import (
	"bufio"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
	"telekom-dungeon/config"
	"time"
)

const (
	ActionRegister               = 1
	ActionEnterTheDungeon        = 2
	ActionKilledTheMonster       = 3
	ActionWentToTheNextFloor     = 4
	ActionWentToThePreviousFloor = 5
	ActionWentToTheBoosFloor     = 6
	ActionKilledTheBoss          = 7
	ActionLeftTheDungeon         = 8
	ActionCannotContinue         = 9
	ActionHeal                   = 10
	ActionDamage                 = 11
)

type PlayerStatus string

const (
	StatusSuccess PlayerStatus = "SUCCESS"
	StatusFail    PlayerStatus = "FAIL"
	StatusDisqual PlayerStatus = "DISQUAL"
)

type PlayerState string

const (
	StateUnknown    PlayerState = "UNKNOWN"
	StateRegistered PlayerState = "REGISTERED"
	StateInDungeon  PlayerState = "IN_DUNGEON"
	StateBossFloor  PlayerState = "BOSS_FLOOR"
	StateTerminal   PlayerState = "TERMINAL"
)

var ValidTransitions = map[PlayerState]map[int]bool{
	StateUnknown: {
		ActionRegister: true,
	},
	StateRegistered: {
		ActionEnterTheDungeon: true,
		ActionCannotContinue:  true,
	},
	StateInDungeon: {
		ActionKilledTheMonster:       true,
		ActionWentToTheNextFloor:     true,
		ActionWentToThePreviousFloor: true,
		ActionWentToTheBoosFloor:     true,
		ActionLeftTheDungeon:         true,
		ActionCannotContinue:         true,
		ActionHeal:                   true,
		ActionDamage:                 true,
	},
	StateBossFloor: {
		ActionKilledTheBoss:  true,
		ActionLeftTheDungeon: true,
		ActionCannotContinue: true,
		ActionHeal:           true,
		ActionDamage:         true,
	},
}

type Player struct {
	id           int
	hp           int
	currentFloor int

	monstersKilled map[int]int //floor: count of killed
	isBossKilled   bool
	clearedCount   int
	clearedFloors  map[int]bool

	finalStatus PlayerStatus
	state       PlayerState

	dungeonEntryTime time.Time
	floorEnterTime   time.Time
	bossEnterTime    time.Time

	totalFloorTime   time.Duration
	bossKillTime     time.Duration
	totalDungeonTime time.Duration
}

type PlayerEvent struct {
	timeOfEvent time.Time
	timeString  string
	playerID    int
	actionID    int
	extra       string
}
type EventHandler func(player *Player, event PlayerEvent, engine *GameEngine)

var eventHandlers = map[int]EventHandler{
	ActionRegister:               handleRegister,
	ActionEnterTheDungeon:        handleEnterTheDungeon,
	ActionKilledTheMonster:       handleKilledTheMonster,
	ActionWentToTheNextFloor:     handleWentToTheNextFloor,
	ActionWentToThePreviousFloor: handleWentToThePreviousFloor,
	ActionWentToTheBoosFloor:     handleWentToTheBossFloor,
	ActionKilledTheBoss:          handleKilledTheBoss,
	ActionLeftTheDungeon:         handleLeftTheDungeon,
	ActionCannotContinue:         handleCannotContinue,
	ActionHeal:                   handleHeal,
	ActionDamage:                 handleDamage,
}

func handleRegister(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateRegistered
	engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] registered\n", event.timeString, event.playerID))
}

func handleEnterTheDungeon(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateInDungeon
	player.currentFloor = 1
	player.dungeonEntryTime = event.timeOfEvent
	player.floorEnterTime = event.timeOfEvent
	engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] entered the dungeon\n", event.timeString, event.playerID))
}

func handleKilledTheMonster(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.monstersKilled[player.currentFloor] < engine.Config.Monsters {
		player.monstersKilled[player.currentFloor] += 1
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] killed the monster\n", event.timeString, event.playerID))

		if player.monstersKilled[player.currentFloor] == engine.Config.Monsters {
			if !player.clearedFloors[player.currentFloor] {
				player.clearedFloors[player.currentFloor] = true
				player.clearedCount++
				timeSpentOnFloor := event.timeOfEvent.Sub(player.floorEnterTime)
				player.totalFloorTime += timeSpentOnFloor
			}
		}
	} else {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
	}
}

func handleWentToTheNextFloor(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.currentFloor < engine.Config.Floors {
		player.currentFloor += 1
		player.floorEnterTime = event.timeOfEvent
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] went to the next floor\n", event.timeString, event.playerID))
	} else {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
	}

}

func handleWentToThePreviousFloor(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.currentFloor <= 1 {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
	} else {
		player.currentFloor -= 1
		player.floorEnterTime = event.timeOfEvent
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] went to the previous floor\n", event.timeString, event.playerID))
	}
}

func handleWentToTheBossFloor(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.currentFloor == engine.Config.Floors {
		player.state = StateBossFloor
		player.bossEnterTime = event.timeOfEvent
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] entered the boss's floor\n", event.timeString, event.playerID))
	} else {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
	}
}

func handleKilledTheBoss(player *Player, event PlayerEvent, engine *GameEngine) {
	if !player.isBossKilled {
		player.isBossKilled = true
		player.bossKillTime = event.timeOfEvent.Sub(player.bossEnterTime)
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] killed the boss\n", event.timeString, event.playerID))
	} else {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
	}
}

func handleLeftTheDungeon(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateTerminal
	player.totalDungeonTime = event.timeOfEvent.Sub(player.dungeonEntryTime)

	if player.clearedCount == engine.Config.Floors-1 && player.isBossKilled {
		player.finalStatus = StatusSuccess
	} else {
		player.finalStatus = StatusFail
	}
	engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] left the dungeon\n", event.timeString, event.playerID))
}

func handleCannotContinue(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateTerminal
	player.finalStatus = StatusDisqual
	if !player.dungeonEntryTime.IsZero() {
		player.totalDungeonTime = event.timeOfEvent.Sub(player.dungeonEntryTime)
	}
	engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] cannot continue due to [%s]\n", event.timeString, event.playerID, event.extra))
}

func handleHeal(player *Player, event PlayerEvent, engine *GameEngine) {
	restoredHealth, err := strconv.Atoi(event.extra)
	if err != nil {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
		return
		// slog.Error("error when parsing extra to health", "error", err)
	}
	if restoredHealth < 0 {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
		return
	}
	if player.hp+restoredHealth > 100 {
		player.hp = 100
	} else {
		player.hp += restoredHealth
	}
	engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] has restored [%d] of health\n", event.timeString, event.playerID, restoredHealth))
}

func handleDamage(player *Player, event PlayerEvent, engine *GameEngine) {
	damage, err := strconv.Atoi(event.extra)
	if err != nil {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
		return
		// slog.Error("error when parsing extra to damage", "error", err)
	}
	if damage < 0 {
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.timeString, event.playerID, event.actionID))
		return
	}
	player.hp -= damage
	engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] received [%d] of damage\n", event.timeString, event.playerID, damage))
	if player.hp <= 0 {
		player.state = StateTerminal
		player.finalStatus = StatusFail
		player.hp = 0
		player.totalDungeonTime = event.timeOfEvent.Sub(player.dungeonEntryTime)
		engine.outLogs = append(engine.outLogs, fmt.Sprintf("[%v] Player [%d] is dead\n", event.timeString, event.playerID))
	}
}

type GameEngine struct {
	Config      config.Config
	Players     map[int]*Player
	closingTime time.Time
	outLogs     []string
}

func (e *GameEngine) HandleEvent(event PlayerEvent) {
	timeString := event.timeOfEvent.Format(time.TimeOnly)
	event.timeString = timeString
	player, exist := e.Players[event.playerID]
	if !exist {
		player = &Player{
			id:             event.playerID,
			hp:             100,
			state:          StateUnknown,
			monstersKilled: make(map[int]int),
			clearedFloors:  make(map[int]bool),
			finalStatus:    StatusDisqual,
		}
		e.Players[event.playerID] = player
	}

	if event.timeOfEvent.After(e.closingTime) {
		if player.state == StateInDungeon || player.state == StateBossFloor {
			player.state = StateTerminal
			player.finalStatus = StatusFail
			player.totalDungeonTime = e.closingTime.Sub(player.dungeonEntryTime)
		}
		return
	}

	if event.actionID == ActionEnterTheDungeon && event.timeOfEvent.Before(e.Config.OpenAt.Time) {
		player.state = StateTerminal
		player.finalStatus = StatusDisqual
		e.outLogs = append(e.outLogs, fmt.Sprintf("[%v] Player [%d] is disqualified\n", timeString, event.playerID))
		return
	}

	allowedEvents, stateExists := ValidTransitions[player.state]

	if player.state == StateTerminal {
		return
	}
	if !allowedEvents[event.actionID] || !stateExists {
		player.state = StateTerminal
		e.outLogs = append(e.outLogs, fmt.Sprintf("[%v] Player [%d] is disqualified\n", timeString, event.playerID))
		return
	}

	handler, exists := eventHandlers[event.actionID]
	if exists {
		handler(player, event, e)
	} else {
		e.outLogs = append(e.outLogs, fmt.Sprintf("[%v] Unknown action [%d] from Player [%d]\n", timeString, event.actionID, event.playerID))
	}

}

func (e *GameEngine) FinalRes() {
	for _, player := range e.Players {
		switch player.state {
		case StateInDungeon, StateBossFloor:
			player.state = StateTerminal
			player.finalStatus = StatusFail
			player.totalDungeonTime = e.closingTime.Sub(player.dungeonEntryTime)
		case StateRegistered:
			player.state = StateTerminal
			player.finalStatus = StatusDisqual
		}
	}

	e.outLogs = append(e.outLogs, "Final report: \n")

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

		e.outLogs = append(e.outLogs, fmt.Sprintf("[%s] %d [%v, %v, %v] HP:%d\n",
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
	}

	defer func() {
		err := file.Close()
		if err != nil {
			slog.Error("error when close file", "error", err)
		}
	}()

	dungeonDuration := time.Duration(cfg.Duration) * time.Hour
	closingTime := cfg.OpenAt.Add(dungeonDuration)

	ge := GameEngine{
		Config:      cfg,
		Players:     map[int]*Player{},
		closingTime: closingTime,
		outLogs:     make([]string, 0),
	}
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

		event.timeOfEvent = event.timeOfEvent.Add(dayOffset)

		if !lastEventTime.IsZero() && event.timeOfEvent.Before(lastEventTime) {
			dayOffset += 24 * time.Hour
			event.timeOfEvent = event.timeOfEvent.Add(24 * time.Hour)
		}
		lastEventTime = event.timeOfEvent

		ge.HandleEvent(event)
	}
	ge.FinalRes()
	for _, logLine := range ge.outLogs {
		fmt.Print(logLine)
	}

}

func parseLine(s string) (PlayerEvent, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return PlayerEvent{}, fmt.Errorf("empty line")
	}

	tokens := strings.SplitN(s, " ", 4)

	timeString := tokens[0]
	timeString = timeString[1 : len(timeString)-1]
	t, err := time.Parse(time.TimeOnly, timeString)
	if err != nil {
		slog.Error("error when parse time", "error", err)
		return PlayerEvent{}, err
	}

	playerID, err := strconv.Atoi(tokens[1])
	if err != nil {
		slog.Error("error when parse id", "error", err)
		return PlayerEvent{}, err
	}

	actionID, err := strconv.Atoi(tokens[2])
	if err != nil {
		slog.Error("error when parse id", "error", err)
		return PlayerEvent{}, err
	}

	var extra string
	if len(tokens) == 4 {
		extra = tokens[3]
	}

	pe := PlayerEvent{
		timeOfEvent: t,
		playerID:    playerID,
		actionID:    actionID,
		extra:       extra,
	}

	return pe, nil
}
