package engine

import (
	"io"
	"telekom-dungeon/internal/config"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setupEngine(floors, monsters int) *GameEngine {
	openTime, _ := time.Parse(time.TimeOnly, "13:00:00")
	cfg := config.Config{
		Floors:   floors,
		Monsters: monsters,
		OpenAt:   config.CustomTime{Time: openTime},
		Duration: 5,
	}
	return NewGameEngine(cfg, io.Discard)
}

func createEvent(timeStr string, pID int, action int, extra string) PlayerEvent {
	t, _ := time.Parse(time.TimeOnly, timeStr)
	return PlayerEvent{
		TimeOfEvent: t,
		TimeString:  timeStr,
		PlayerID:    pID,
		ActionID:    action,
		Extra:       extra,
	}
}

func TestUnregisteredPlayersDisqualified(t *testing.T) {
	ge := setupEngine(2, 2)

	rawEvents := []struct {
		timeStr  string
		playerID int
		actionID int
	}{
		{"14:00:00", 1, ActionEnterTheDungeon},
		{"14:00:01", 2, ActionKilledTheMonster},
		{"14:00:02", 3, ActionKilledTheBoss},
		{"14:00:03", 4, ActionDamage},
		{"14:00:04", 5, ActionLeftTheDungeon},
		{"14:00:05", 6, ActionHeal},
		{"14:00:06", 7, ActionWentToTheNextFloor},
		{"14:00:07", 8, ActionWentToThePreviousFloor},
		{"14:00:09", 9, ActionWentToTheBossFloor},
		{"14:00:10", 10, ActionCannotContinue},
	}

	for _, raw := range rawEvents {
		ge.HandleEvent(createEvent(raw.timeStr, raw.playerID, raw.actionID, ""))
	}

	for _, raw := range rawEvents {
		player := ge.Players[raw.playerID]
		require.Equal(t, StateTerminal, player.state)
		require.Equal(t, StatusDisqual, player.finalStatus)

	}
}

func TestPlayerDeath(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 10

	events := []PlayerEvent{
		createEvent("14:00:00", pID, ActionRegister, ""),
		createEvent("14:00:01", pID, ActionEnterTheDungeon, ""),
		createEvent("14:00:01", pID, ActionDamage, "120"),
	}

	for _, e := range events {
		ge.HandleEvent(e)
	}

	player := ge.Players[pID]
	require.Equal(t, StateTerminal, player.state)
	require.Equal(t, StatusFail, player.finalStatus)
	require.Equal(t, player.hp, 0)
}

func TestHealthCap(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 7

	ge.HandleEvent(createEvent("14:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("14:00:01", pID, ActionEnterTheDungeon, ""))

	ge.HandleEvent(createEvent("14:00:01", pID, ActionDamage, "20"))
	ge.HandleEvent(createEvent("14:00:01", pID, ActionHeal, "50"))

	require.Equal(t, 100, ge.Players[pID].hp)
}

func TestHappyPath(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))
	ge.HandleEvent(createEvent("13:02:00", pID, ActionKilledTheMonster, ""))
	ge.HandleEvent(createEvent("13:03:00", pID, ActionWentToTheNextFloor, ""))
	ge.HandleEvent(createEvent("13:04:00", pID, ActionWentToTheBossFloor, ""))
	ge.HandleEvent(createEvent("13:05:00", pID, ActionKilledTheBoss, ""))
	ge.HandleEvent(createEvent("13:06:00", pID, ActionLeftTheDungeon, ""))

	player := ge.Players[pID]
	require.Equal(t, StatusSuccess, player.finalStatus)
	require.Equal(t, StateTerminal, player.state)
}

func TestMonsterLimit(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))
	ge.HandleEvent(createEvent("13:02:00", pID, ActionKilledTheMonster, ""))

	ge.HandleEvent(createEvent("13:03:00", pID, ActionKilledTheMonster, ""))

	player := ge.Players[pID]
	require.Equal(t, 1, player.clearedCount)
}

func TestDungeonTimeout(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))

	ge.HandleEvent(createEvent("18:00:01", pID, ActionKilledTheMonster, ""))

	player := ge.Players[pID]
	require.Equal(t, StateTerminal, player.state)
	require.Equal(t, StatusFail, player.finalStatus)
}

func TestEarlyExit(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))
	ge.HandleEvent(createEvent("13:02:00", pID, ActionLeftTheDungeon, ""))

	player := ge.Players[pID]
	require.Equal(t, StatusFail, player.finalStatus)
}

func TestFloorBoundaries(t *testing.T) {
	ge := setupEngine(3, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))

	ge.HandleEvent(createEvent("13:02:00", pID, ActionWentToThePreviousFloor, ""))

	player := ge.Players[pID]
	require.Equal(t, 1, player.currentFloor)
}

func TestBossEntryRequirement(t *testing.T) {
	ge := setupEngine(5, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))

	ge.HandleEvent(createEvent("13:02:00", pID, ActionWentToTheBossFloor, ""))

	player := ge.Players[pID]
	require.NotEqual(t, StateBossFloor, player.state)
}

func TestInvalidDamageData(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 1

	ge.HandleEvent(createEvent("13:00:00", pID, ActionRegister, ""))
	ge.HandleEvent(createEvent("13:01:00", pID, ActionEnterTheDungeon, ""))

	ge.HandleEvent(createEvent("13:02:00", pID, ActionDamage, " some_junk_data "))

	player := ge.Players[pID]
	require.Equal(t, 100, player.hp)
}
func TestEntryBeforeOpening(t *testing.T) {
	ge := setupEngine(2, 1)
	pID := 1

	ge.HandleEvent(createEvent("12:00:00", pID, ActionRegister, ""))
	require.Equal(t, StateRegistered, ge.Players[pID].state)

	ge.HandleEvent(createEvent("12:59:59", pID, ActionEnterTheDungeon, ""))

	player := ge.Players[pID]
	require.Equal(t, StatusDisqual, player.finalStatus)
	require.Equal(t, StateTerminal, player.state)
}

func TestMidnightTransitionLogic(t *testing.T) {
	openTime, _ := time.Parse(time.TimeOnly, "23:00:00")
	cfg := config.Config{
		Floors:   2,
		Monsters: 1,
		OpenAt:   config.CustomTime{Time: openTime},
		Duration: 2,
	}
	ge := NewGameEngine(cfg, io.Discard)
	pID := 1

	t1, _ := time.Parse(time.TimeOnly, "23:50:00")
	ge.HandleEvent(PlayerEvent{
		TimeOfEvent: t1,
		TimeString:  "23:50:00",
		PlayerID:    pID,
		ActionID:    ActionRegister,
	})

	t2, _ := time.Parse(time.TimeOnly, "00:10:00")
	t2 = t2.Add(24 * time.Hour)

	ge.HandleEvent(PlayerEvent{
		TimeOfEvent: t2,
		TimeString:  "00:10:00",
		PlayerID:    pID,
		ActionID:    ActionEnterTheDungeon,
	})

	player := ge.Players[pID]

	require.Equal(t, StateInDungeon, player.state)
	require.Equal(t, 1, player.currentFloor)

	require.True(t, player.dungeonEntryTime.After(openTime))
}
