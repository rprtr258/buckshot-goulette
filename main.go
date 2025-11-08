package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

type playerIndex int

type bullet bool

const (
	bulletBlank bullet = false
	bulletReal  bullet = true
)

type bonus int

const (
	bonusLens bonus = iota
	bonusHandcuffs
	bonusBeer
	bonusCigarette
	bonusSaw
	bonusCOUNT
)

type mood int

const (
	mood0 mood = iota
	mood1
	mood2
)

type player struct {
	name  string
	color int
}

func (p player) String() string {
	return fmt.Sprintf("\033[%dm%s\033[0m", p.color, p.name)
}

type gamestate struct {
	platform

	damage                                               int
	bonuses                                              [2][bonusCOUNT]int
	healths                                              [2]int
	players                                              [2]player
	currentPlayer, nextPlayer                            playerIndex
	isHandcuffsStatusLocked, isHandcuffsStatusLastLocked bool
	level                                                int
	mood                                                 mood
	counter, bulletsnum                                  int
	isGameover                                           bool

	gunlen, guncap, bullets int
	gun                     []bullet
}

func statusbarHealthString(gs *gamestate, health int) string {
	if gs.level == 2 && health == 1 {
		return "\033[31mx\033[0m"
	}
	return fmt.Sprintf("%d", health)
}

func printStatusbar(gs *gamestate) {
	gs.println(fmt.Sprintf(
		"%s's health:%s | %s's health:%s | level:%d",
		gs.players[0], statusbarHealthString(gs, gs.healths[0]),
		gs.players[1], statusbarHealthString(gs, gs.healths[1]),
		gs.level+1,
	))
	gs.println(fmt.Sprintf(
		"боевых: %d | холостых: %d",
		gs.bullets,
		gs.gunlen-gs.bullets,
	))
}

func bonusesMenu(gs *gamestate) {
	bonuses := gs.bonuses[gs.currentPlayer]
	bonusNames := []string{"лупа", "наручники", "пиво", "сигарета", "ножовка"}
	for {
		options := []string{}
		for bonusType, bonus := range bonuses {
			if bonus > 0 {
				options = append(options, fmt.Sprintf("%s (%d)", bonusNames[bonusType], bonus))
			}
		}
		if len(options) == 0 {
			gs.println("у вас нет бонусов")
			return
		}

		gs.clear()
		printStatusbar(gs)
		choose := gs.pick(gs.players[gs.currentPlayer].String()+", выбери бонус:",
			append(options,
				"вернуться",
				"справка",
			)...)
		switch choose {
		case len(options):
			gs.clear()
			return
		case len(options) + 1:
			gs.println("Лупа        позволяет посмотреть, какой патрон сейчас заряжен")
			gs.println("Сигареты    добавляют одно очко здоровья")
			gs.println("Банка пива  позволяет выстрелить в воздух")
			gs.println("Ножовка     отрезает часть дула, позволяя нанести двойной урон")
			gs.println("Наручники   противник пропускает ход")
		default:
			bonusFuncs := []func(*gamestate){
				bonusLens:      lens,
				bonusHandcuffs: handcuffs,
				bonusBeer:      beer,
				bonusCigarette: cigarette,
				bonusSaw:       saw,
			}
			bonusFuncs[choose](gs)
			return
		}
	}
}

func lens(gs *gamestate) {
	if gs.gun[gs.counter] == bulletReal {
		gs.println("\033[31mбоевой\033[0m")
		gs.mood = mood1
	} else {
		gs.println("\033[31mхолостой\033[0m")
		gs.mood = mood0
	}
	gs.bonuses[gs.currentPlayer][bonusLens]--

	gs.sleep(2)
}

func handcuffs(gs *gamestate) {
	if gs.isHandcuffsStatusLocked || gs.isHandcuffsStatusLastLocked {
		gs.println(gs.players[gs.nextPlayer].String() + " уже закован в наручники")
	} else {
		gs.isHandcuffsStatusLocked = true
		gs.bonuses[gs.currentPlayer][bonusHandcuffs]--
		gs.println(gs.players[gs.currentPlayer].String() + " заковал " + gs.players[gs.nextPlayer].String() + " в наручники")
	}

	gs.sleep(2)
}

func beer(gs *gamestate) {
	gs.println(gs.players[gs.currentPlayer].String() + " выпил пиво")
	gs.sleep(2)
	gs.println(gs.players[gs.currentPlayer].String() + " стреляет")
	gs.sleep(2)

	if gs.gun[gs.counter] == bulletReal {
		gs.println("\033[31mбах\033[0m")
		gs.bullets--
	} else {
		gs.println("\033[32mщёлк\033[0m")
	}
	gs.bonuses[gs.currentPlayer][bonusBeer]--
	gs.counter++
	gs.gunlen--
	if gs.counter > gs.guncap-1 {
		magazinregen(gs)
	}
	gs.damage = 1

	gs.sleep(2)
}

func cigarette(gs *gamestate) {
	gs.bonuses[gs.currentPlayer][bonusCigarette]--
	gs.println(gs.players[gs.currentPlayer].String() + " покурил")

	gs.sleep(2)

	if gs.healths[gs.currentPlayer] == 1 && gs.level == 2 {
		gs.clear()
		printStatusbar(gs)

		gs.println("здоровье не восполенено")

		gs.sleep(2)
		gs.clear()
	} else {
		if gs.healths[gs.currentPlayer] < 7 {
			gs.healths[gs.currentPlayer]++
		}
	}
}

func saw(gs *gamestate) {
	gs.bonuses[gs.currentPlayer][bonusSaw]--
	gs.println(gs.players[gs.currentPlayer].String() + " сделал обрез")
	gs.damage = 2

	gs.sleep(2)
}

func winnerqualifier(gs *gamestate, winner, target playerIndex) {
	if target == 1 {
		gs.println(gs.players[gs.currentPlayer].String() + " стреляет в себя")
		if gs.gun[gs.counter] == bulletReal {
			playerchanger(gs)
		}
	} else {
		gs.println(gs.players[gs.currentPlayer].String() + " стреляет в " + gs.players[gs.nextPlayer].String())
	}
	if gs.gun[gs.counter] == bulletBlank {
		gs.println("\033[32mщёлк\033[0m")
		gs.sleep(1)
		return
	} else {
		gs.println("\033[31mбах\033[0m")
		gs.sleep(1)
	}

	gs.bullets--
	if winner == gs.currentPlayer {
		gs.healths[gs.nextPlayer] -= gs.damage
	} else {
		gs.healths[gs.currentPlayer] -= gs.damage
	}
	if gs.healths[0] < 1 || gs.healths[1] < 1 {
		gs.isGameover = true
		gs.println("Выиграл " + gs.players[winner].String() + "!")
		gs.sleep(3)
	}
}

func playerchanger(gs *gamestate) {
	gs.currentPlayer, gs.nextPlayer = gs.nextPlayer, gs.currentPlayer
	gs.isHandcuffsStatusLastLocked = false
	gs.isHandcuffsStatusLocked = false
}

var _dealerReplicas = [...]string{"хм", "интересно!", "..."}

func dealer(gs *gamestate) {
	gs.mood = mood0
	gs.println(gs.players[gs.currentPlayer].String() + _dealerReplicas[gs.randintn(len(_dealerReplicas))])
	gs.sleep(1)
	if gs.bullets == 0 {
		gs.mood = mood2
	}
	chance := 100 * gs.bullets / gs.gunlen
	rnd := chance + (gs.randintn(100)+1)*(100-chance)/100
	const moodchangerplank = 95
	if rnd > moodchangerplank {
		gs.mood = mood1
	}

	if gs.mood != mood2 {
		bonuses := gs.bonuses[gs.currentPlayer]
		if bonuses[bonusLens] != 0 && gs.mood == mood1 {
			lens(gs)
		}
		for bonuses[bonusCigarette] != 0 {
			cigarette(gs)
		}
		if bonuses[bonusHandcuffs] != 0 && !gs.isHandcuffsStatusLastLocked && !gs.isHandcuffsStatusLocked {
			if gs.randintn(2) == 1 {
				handcuffs(gs)
				gs.mood = mood1
			}
		}
		if bonuses[bonusSaw] != 0 && gs.mood == mood1 && gs.healths[gs.currentPlayer] > 1 {
			saw(gs)
		}
		if bonuses[bonusBeer] != 0 {
			if gs.randintn(2) == 1 && gs.mood == mood1 {
				beer(gs)
			}
		}
	}

	gs.clear()
	printStatusbar(gs)

	const plank = 80
	var target playerIndex
	if rnd > plank && gs.mood == mood0 || gs.mood == mood1 {
		target = 2
		gs.println(gs.players[gs.currentPlayer].String() + ", ты готов умереть?")
	} else {
		target = 1
		gs.println(gs.players[gs.currentPlayer].String() + ", попытаем удачу?")
	}

	gs.sleep(time.Second * 3 / 2)
	targetchoose(gs, target)
}

func targetchoose(gs *gamestate, target playerIndex) {
	if target == 1 {
		winnerqualifier(gs, gs.nextPlayer, target)
		return
	}

	winnerqualifier(gs, gs.currentPlayer, target)
	if !gs.isHandcuffsStatusLocked {
		playerchanger(gs)
	}
	gs.isHandcuffsStatusLastLocked = gs.isHandcuffsStatusLocked
	gs.isHandcuffsStatusLocked = false
}

func magazinregen(gs *gamestate) {
	gs.counter = 0
	gs.guncap = (1 << gs.level) * 3
	gs.bulletsnum = 1 + gs.level*3
	gs.gunlen = gs.guncap
	gs.bullets = gs.bulletsnum

	for i := range gs.bullets {
		gs.gun[i] = bulletReal
	}
	for i := gs.bullets; i < gs.gunlen; i++ {
		gs.gun[i] = bulletBlank
	}
	rand.Shuffle(gs.gunlen, func(i, j int) {
		gs.gun[i], gs.gun[j] = gs.gun[j], gs.gun[i]
	})

	gs.clear()
	printStatusbar(gs)
	gs.println(fmt.Sprintf(
		"%d боевых %d холостых",
		gs.bullets, gs.gunlen-gs.bullets,
	))
	gs.sleep(3)
	gs.clear()

	// bonus giver
	for playerI := range gs.bonuses {
		bonussumcounter := 0
		for _, n := range gs.bonuses[playerI] {
			bonussumcounter += n
		}

		// bonus generator
		for i := 0; i < gs.level*2-bonussumcounter; i++ {
			gs.bonuses[playerI][gs.randintn(int(bonusCOUNT))]++
		}
	}
}

func run(s platform) {
	s.clear()

	firstPlayerName := s.readString("Первый участник, представьтесь", func(s string) error {
		if s == "" {
			return errors.New("имя не может быть пустым")
		}
		return nil
	})
	secondPlayerName := s.readString("Второй участник, представьтесь", func(s string) error {
		if s == "" {
			return errors.New("имя не может быть пустым")
		}
		if s == firstPlayerName {
			return errors.New("имя не может совпадать с первым игроком")
		}
		return nil
	})
	s.clear()

	// levels loop
	for level := range 3 {
		health := 2 + level
		gs := gamestate{
			platform:      s,
			gunlen:        3,
			bullets:       1,
			damage:        1,
			bonuses:       [2][bonusCOUNT]int{{0, 0, 0, 0, 0}, {0, 0, 0, 0, 0}},
			healths:       [2]int{health, health},
			counter:       0,
			level:         level,
			currentPlayer: 0, nextPlayer: 1,
			isGameover:              false,
			isHandcuffsStatusLocked: false, isHandcuffsStatusLastLocked: false,
			players: [2]player{
				{firstPlayerName, 31},
				{secondPlayerName, 32},
			},
			mood: mood0,
			// not initialized
			gun:        make([]bullet, 20),
			guncap:     0,
			bulletsnum: 0,
		}
		magazinregen(&gs)
		// level loop: players shoot one by one
		for !gs.isGameover {
			if gs.players[gs.currentPlayer].name != "dealer" {
				// turn loop: apply bonuses and shoot
			TURN_LOOP:
				for {
					printStatusbar(&gs)
					target := s.pick(gs.players[gs.currentPlayer].String()+", выбери цель:",
						"выстрелить в себя",
						"выстрелить в оппонента",
						"посмотреть бонусы",
					)
					switch target {
					case 0, 1:
						targetchoose(&gs, playerIndex(target+1))
						break TURN_LOOP
					case 3:
						bonusesMenu(&gs)
					}
				}
			} else {
				dealer(&gs)
			}
			gs.gunlen--
			gs.counter++
			gs.damage = 1
			if gs.counter == gs.guncap && !gs.isGameover {
				magazinregen(&gs)
			}
		}
		gs.isGameover = false

		s.println("level up")
		s.sleep(3)
		s.clear()
	}
}

func main() {
	run(termPlatform{})
}
