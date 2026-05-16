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
		1: true, // Только регистрация
	},
	StateRegistered: {
		2: true, // Вход в подземелье
		9: true, // Не может продолжать
		// 11: true, // Урон до входа
	},
	StateInDungeon: {
		3:  true, // Убил монстра
		4:  true, // След. этаж
		5:  true, // Пред. этаж
		6:  true, // Пошел к боссу
		8:  true, // Вышел из данжа
		9:  true, // Не может продолжать
		10: true, // Лечение
		11: true, // Урон
	},
	StateBossFloor: {
		7:  true, // Убил босса
		8:  true, // Вышел из данжа
		9:  true, // Не может продолжать
		10: true, // Лечение
		11: true, // Урон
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
	Config  config.Config
	Players map[int]*Player
}

func (e *GameEngine) HandleEvent(rawEvent PlayerEvent) {
	timeString := rawEvent.timeOfEvent.Format(time.TimeOnly)

	_, playerExist := e.Players[rawEvent.playerID]
	if !playerExist {
		e.Players[rawEvent.playerID] = &Player{
			id:             rawEvent.playerID,
			hp:             100,
			state:          StateUnknown,
			monstersKilled: make(map[int]int),
			clearedFloors:  make(map[int]bool),
			finalStatus:    StatusDisqual, // а что если пользователь зарегистрировался, но ничего не сделал за партию
		}
	}
	player := e.Players[rawEvent.playerID]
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
	case 1:
		player.state = StateRegistered
		fmt.Printf("[%v] Player [%d] registered\n", timeString, rawEvent.playerID)
	case 2:
		player.state = StateInDungeon
		player.currentFloor = 1
		player.dungeonEntryTime = rawEvent.timeOfEvent
		player.floorEnterTime = rawEvent.timeOfEvent
		fmt.Printf("[%v] Player [%d] entered the dungeon\n", timeString, rawEvent.playerID)
	case 3:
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
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case 4:
		if player.currentFloor < e.Config.Floors {
			player.currentFloor += 1
			fmt.Printf("[%v] Player [%d] went to the next floor\n", timeString, rawEvent.playerID)
		} else {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case 5:
		if player.currentFloor <= 0 {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		} else {
			player.currentFloor -= 1
			fmt.Printf("[%v] Player [%d] went to the previous floor\n", timeString, rawEvent.playerID)
		}
	case 6:
		if player.currentFloor == e.Config.Floors {
			player.state = StateBossFloor
			player.bossEnterTime = rawEvent.timeOfEvent
			fmt.Printf("[%v] Player [%d] entered the boss's floor\n", timeString, rawEvent.playerID)
		} else {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case 7:
		if !player.isBossKilled {
			player.isBossKilled = true
			player.bossKillTime = rawEvent.timeOfEvent.Sub(player.bossEnterTime)
			fmt.Printf("[%v] Player [%d] killed the boss\n", timeString, rawEvent.playerID)
		} else {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
		}
	case 8:
		player.state = StateTerminal
		player.totalDungeonTime = rawEvent.timeOfEvent.Sub(player.dungeonEntryTime)

		if player.clearedCount == e.Config.Floors-1 && player.isBossKilled {
			player.finalStatus = StatusSuccess
		} else {
			player.finalStatus = StatusFail
		}
		fmt.Printf("[%v] Player [%d] left the dungeon\n", timeString, rawEvent.playerID)
	case 9:
		player.state = StateTerminal
		player.finalStatus = StatusDisqual
		player.totalDungeonTime = rawEvent.timeOfEvent.Sub(player.dungeonEntryTime)
		fmt.Printf("[%v] Player [%d] cannot continue due to [%s]\n", timeString, rawEvent.playerID, rawEvent.extra)
	case 10:
		restoredHealth, err := strconv.Atoi(rawEvent.extra)
		if err != nil {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
			// slog.Error("error when parsing extra to health", "error", err)
		}
		if restoredHealth < 0 {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
		}
		if player.hp+restoredHealth > 100 {
			player.hp = 100
		} else {
			player.hp += restoredHealth
		}
		fmt.Printf("[%v] Player [%d] has restored [%d] of health\n", timeString, rawEvent.playerID, restoredHealth)
	case 11:
		damage, err := strconv.Atoi(rawEvent.extra)
		if err != nil {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
			// slog.Error("error when parsing extra to damage", "error", err)
		}
		if damage < 0 {
			fmt.Printf("[%v] Player [%d] makes imposible move [%d]\n", timeString, rawEvent.playerID, rawEvent.actionID)
			return
		}
		player.hp -= damage
		fmt.Printf("[%v] Player [%d] recieved [%d] of damage\n", timeString, rawEvent.playerID, damage)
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
	fmt.Printf("\nFinal report: \n")
	for _, player := range e.Players {
		var avgFloorTime time.Duration
		if e.Config.Floors > 1 {
			avgFloorTime = player.totalFloorTime / time.Duration(e.Config.Floors-1)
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
	ge := GameEngine{
		Config:  cfg,
		Players: map[int]*Player{},
	}
	input := bufio.NewScanner(file)

	for input.Scan() {
		if input.Err() != nil {
			slog.Error("error when processing line", "error", input.Err())
		}
		event := parseLine(input.Text())
		ge.HandleEvent(event)
	}
	ge.FinalRes()

}

func parseLine(s string) PlayerEvent {
	tokens := strings.Split(s, " ")

	timeString := tokens[0]
	timeString = timeString[1 : len(timeString)-1]
	t, err := time.Parse(time.TimeOnly, timeString)
	if err != nil {
		slog.Error("error when parse time", "error", err)
		return PlayerEvent{}
	}

	playerID, err := strconv.Atoi(tokens[1])
	if err != nil {
		slog.Error("error when parse id", "error", err)
		return PlayerEvent{}
	}

	actionID, err := strconv.Atoi(tokens[2])
	if err != nil {
		slog.Error("error when parse id", "error", err)
		return PlayerEvent{}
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

	return pe
}
