package main

import (
	"bufio"
	"flag"
	"fmt"
	"log/slog"
	"os"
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
	playerID    int
	actionID    int
	extra       string
}

type GameEngine struct {
	Config      config.Config
	Players     map[int]*Player
	closingTime time.Time
}

func (e *GameEngine) HandleEvent(rawEvent PlayerEvent) {
	timeString := rawEvent.timeOfEvent.Format(time.TimeOnly)

	player, exist := e.Players[rawEvent.playerID]
	if !exist {
		player = &Player{
			id:             rawEvent.playerID,
			hp:             100,
			state:          StateUnknown,
			monstersKilled: make(map[int]int),
			clearedFloors:  make(map[int]bool),
			finalStatus:    StatusDisqual, // а что если пользователь зарегистрировался, но ничего не сделал за партию
		}
		e.Players[rawEvent.playerID] = player
	}

	if rawEvent.timeOfEvent.After(e.closingTime) {
		if player.state == StateInDungeon || player.state == StateBossFloor {
			player.state = StateTerminal
			player.finalStatus = StatusFail
			player.totalDungeonTime = e.closingTime.Sub(player.dungeonEntryTime)
		}
		return
	}
	allowedEvents, stateExists := ValidTransitions[player.state]

	if player.state == StateTerminal {
		return
	}
	if !allowedEvents[rawEvent.actionID] || !stateExists {
		player.state = StateTerminal
		fmt.Printf("[%v] Player [%d] is disqualified\n", timeString, rawEvent.playerID)
		return
	}

	switch rawEvent.actionID {
	case ActionRegister:
		player.state = StateRegistered
		fmt.Printf("[%v] Player [%d] registered\n", timeString, rawEvent.playerID)
	case ActionEnterTheDungeon:
		player.state = StateInDungeon
		player.currentFloor = 1
		player.dungeonEntryTime = rawEvent.timeOfEvent
		player.floorEnterTime = rawEvent.timeOfEvent
		fmt.Printf("[%v] Player [%d] entered the dungeon\n", timeString, rawEvent.playerID)
	case ActionKilledTheMonster:
		if player.monstersKilled[player.currentFloor] < e.Config.Monsters {
			player.monstersKilled[player.currentFloor] += 1
			fmt.Printf("[%v] Player [%d] killed the monster\n", timeString, rawEvent.playerID)

			if player.monstersKilled[player.currentFloor] == e.Config.Monsters {
				if !player.clearedFloors[player.currentFloor] {
					player.clearedFloors[player.currentFloor] = true
					player.clearedCount++
					timeSpentOnFloor := rawEvent.timeOfEvent.Sub(player.floorEnterTime)
					player.totalFloorTime += timeSpentOnFloor
				}
			}
		} else {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case ActionWentToTheNextFloor:
		if player.currentFloor < e.Config.Floors {
			player.currentFloor += 1
			player.floorEnterTime = rawEvent.timeOfEvent
			fmt.Printf("[%v] Player [%d] went to the next floor\n", timeString, rawEvent.playerID)
		} else {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case ActionWentToThePreviousFloor:
		if player.currentFloor <= 1 {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		} else {
			player.currentFloor -= 1
			player.floorEnterTime = rawEvent.timeOfEvent
			fmt.Printf("[%v] Player [%d] went to the previous floor\n", timeString, rawEvent.playerID)
		}
	case ActionWentToTheBoosFloor:
		if player.currentFloor == e.Config.Floors {
			player.state = StateBossFloor
			player.bossEnterTime = rawEvent.timeOfEvent
			fmt.Printf("[%v] Player [%d] entered the boss's floor\n", timeString, rawEvent.playerID)
		} else {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case ActionKilledTheBoss:
		if !player.isBossKilled {
			player.isBossKilled = true
			player.bossKillTime = rawEvent.timeOfEvent.Sub(player.bossEnterTime)
			fmt.Printf("[%v] Player [%d] killed the boss\n", timeString, rawEvent.playerID)
		} else {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case ActionLeftTheDungeon:
		player.state = StateTerminal
		player.totalDungeonTime = rawEvent.timeOfEvent.Sub(player.dungeonEntryTime)

		if player.clearedCount == e.Config.Floors-1 && player.isBossKilled {
			player.finalStatus = StatusSuccess
		} else {
			player.finalStatus = StatusFail
		}
		fmt.Printf("[%v] Player [%d] left the dungeon\n", timeString, rawEvent.playerID)
	case ActionCannotContinue:
		player.state = StateTerminal
		player.finalStatus = StatusDisqual
		if !player.dungeonEntryTime.IsZero() {
			player.totalDungeonTime = rawEvent.timeOfEvent.Sub(player.dungeonEntryTime)
		}
		fmt.Printf("[%v] Player [%d] cannot continue due to [%s]\n", timeString, rawEvent.playerID, rawEvent.extra)
	case ActionHeal:
		restoredHealth, err := strconv.Atoi(rawEvent.extra)
		if err != nil {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
			// slog.Error("error when parsing extra to health", "error", err)
		}
		if restoredHealth < 0 {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
		}
		if player.hp+restoredHealth > 100 {
			player.hp = 100
		} else {
			player.hp += restoredHealth
		}
		fmt.Printf("[%v] Player [%d] has restored [%d] of health\n", timeString, rawEvent.playerID, restoredHealth)
	case ActionDamage:
		damage, err := strconv.Atoi(rawEvent.extra)
		if err != nil {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
			// slog.Error("error when parsing extra to damage", "error", err)
		}
		if damage < 0 {
			fmt.Printf("[%v] Player [%d] makes impossible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
		}
		player.hp -= damage
		fmt.Printf("[%v] Player [%d] received [%d] of damage\n", timeString, rawEvent.playerID, damage)
		if player.hp <= 0 {
			player.state = StateTerminal
			player.finalStatus = StatusFail
			player.hp = 0
			player.totalDungeonTime = rawEvent.timeOfEvent.Sub(player.dungeonEntryTime)
			fmt.Printf("[%v] Player [%d] is dead\n", timeString, rawEvent.playerID)
		}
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

	fmt.Printf("\nFinal report: \n")
	for _, player := range e.Players {
		var avgFloorTime time.Duration
		if player.clearedCount > 0 {
			avgFloorTime = player.totalFloorTime / time.Duration(player.clearedCount)
		}

		fmt.Printf("[%s] %d [%v, %v, %v] HP:%d\n", player.finalStatus, player.id, DurationToTimeOnly(player.totalDungeonTime), DurationToTimeOnly(avgFloorTime), DurationToTimeOnly(player.bossKillTime), player.hp)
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
	flag.StringVar(&configPath, "config", "config.json", "configuration file")
	flag.Parse()

	cfg := config.GetConfig(configPath)

	fmt.Println(cfg)

	file, err := os.Open("events")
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
	}
	input := bufio.NewScanner(file)
	var lastEventTime time.Time

	for input.Scan() {
		if input.Err() != nil {
			slog.Error("error when processing line", "error", input.Err())
		}
		event, err := parseLine(input.Text())
		if err != nil {
			continue
		}
		if !lastEventTime.IsZero() && event.timeOfEvent.Before(lastEventTime) {
			slog.Error("events are not ordered by time", "current", event.timeOfEvent, "previous", lastEventTime)
			os.Exit(1)
		}
		ge.HandleEvent(event)
	}
	ge.FinalRes()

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
