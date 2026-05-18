package engine

import (
	"fmt"
	"strconv"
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
		ActionWentToTheBossFloor:     true,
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

type EventHandler func(player *Player, event PlayerEvent, engine *GameEngine)

var eventHandlers = map[int]EventHandler{
	ActionRegister:               handleRegister,
	ActionEnterTheDungeon:        handleEnterTheDungeon,
	ActionKilledTheMonster:       handleKilledTheMonster,
	ActionWentToTheNextFloor:     handleWentToTheNextFloor,
	ActionWentToThePreviousFloor: handleWentToThePreviousFloor,
	ActionWentToTheBossFloor:     handleWentToTheBossFloor,
	ActionKilledTheBoss:          handleKilledTheBoss,
	ActionLeftTheDungeon:         handleLeftTheDungeon,
	ActionCannotContinue:         handleCannotContinue,
	ActionHeal:                   handleHeal,
	ActionDamage:                 handleDamage,
}

func handleRegister(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateRegistered
	engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] registered\n", event.TimeString, event.PlayerID))
}

func handleEnterTheDungeon(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateInDungeon
	player.currentFloor = 1
	player.dungeonEntryTime = event.TimeOfEvent
	player.floorEnterTime = event.TimeOfEvent
	engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] entered the dungeon\n", event.TimeString, event.PlayerID))
}

func handleKilledTheMonster(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.monstersKilled[player.currentFloor] < engine.Config.Monsters {
		player.monstersKilled[player.currentFloor] += 1
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] killed the monster\n", event.TimeString, event.PlayerID))

		if player.monstersKilled[player.currentFloor] == engine.Config.Monsters {
			if !player.clearedFloors[player.currentFloor] {
				player.clearedFloors[player.currentFloor] = true
				player.clearedCount++
				timeSpentOnFloor := event.TimeOfEvent.Sub(player.floorEnterTime)
				player.totalFloorTime += timeSpentOnFloor
			}
		}
	} else {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
	}
}

func handleWentToTheNextFloor(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.currentFloor < engine.Config.Floors {
		player.currentFloor += 1
		player.floorEnterTime = event.TimeOfEvent
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] went to the next floor\n", event.TimeString, event.PlayerID))
	} else {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
	}

}

func handleWentToThePreviousFloor(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.currentFloor <= 1 {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
	} else {
		player.currentFloor -= 1
		player.floorEnterTime = event.TimeOfEvent
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] went to the previous floor\n", event.TimeString, event.PlayerID))
	}
}

func handleWentToTheBossFloor(player *Player, event PlayerEvent, engine *GameEngine) {
	if player.currentFloor == engine.Config.Floors {
		player.state = StateBossFloor
		player.bossEnterTime = event.TimeOfEvent
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] entered the boss's floor\n", event.TimeString, event.PlayerID))
	} else {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
	}
}

func handleKilledTheBoss(player *Player, event PlayerEvent, engine *GameEngine) {
	if !player.isBossKilled {
		player.isBossKilled = true
		player.bossKillTime = event.TimeOfEvent.Sub(player.bossEnterTime)
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] killed the boss\n", event.TimeString, event.PlayerID))
	} else {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
	}
}

func handleLeftTheDungeon(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateTerminal
	player.totalDungeonTime = event.TimeOfEvent.Sub(player.dungeonEntryTime)

	if player.clearedCount == engine.Config.Floors-1 && player.isBossKilled {
		player.finalStatus = StatusSuccess
	} else {
		player.finalStatus = StatusFail
	}
	engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] left the dungeon\n", event.TimeString, event.PlayerID))
}

func handleCannotContinue(player *Player, event PlayerEvent, engine *GameEngine) {
	player.state = StateTerminal
	player.finalStatus = StatusDisqual
	if !player.dungeonEntryTime.IsZero() {
		player.totalDungeonTime = event.TimeOfEvent.Sub(player.dungeonEntryTime)
	}
	engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] cannot continue due to [%s]\n", event.TimeString, event.PlayerID, event.Extra))
}

func handleHeal(player *Player, event PlayerEvent, engine *GameEngine) {
	restoredHealth, err := strconv.Atoi(event.Extra)
	if err != nil {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
		return
	}
	if restoredHealth < 0 {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
		return
	}
	if player.hp+restoredHealth > 100 {
		player.hp = 100
	} else {
		player.hp += restoredHealth
	}
	engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] has restored [%d] of health\n", event.TimeString, event.PlayerID, restoredHealth))
}

func handleDamage(player *Player, event PlayerEvent, engine *GameEngine) {
	damage, err := strconv.Atoi(event.Extra)
	if err != nil {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
		return
	}
	if damage < 0 {
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] makes impossible move [%d]\n", event.TimeString, event.PlayerID, event.ActionID))
		return
	}
	player.hp -= damage
	engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] received [%d] of damage\n", event.TimeString, event.PlayerID, damage))
	if player.hp <= 0 {
		player.state = StateTerminal
		player.finalStatus = StatusFail
		player.hp = 0
		player.totalDungeonTime = event.TimeOfEvent.Sub(player.dungeonEntryTime)
		engine.OutLogs = append(engine.OutLogs, fmt.Sprintf("[%v] Player [%d] is dead\n", event.TimeString, event.PlayerID))
	}
}
