package engine

import "time"

const (
	ActionRegister               = 1
	ActionEnterTheDungeon        = 2
	ActionKilledTheMonster       = 3
	ActionWentToTheNextFloor     = 4
	ActionWentToThePreviousFloor = 5
	ActionWentToTheBossFloor     = 6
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
	TimeOfEvent time.Time
	TimeString  string
	PlayerID    int
	ActionID    int
	Extra       string
}
