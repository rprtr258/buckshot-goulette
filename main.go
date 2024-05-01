package main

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
	return sprintf("\033[%dm%s\033[0m", p.color, p.name)
}

type gamestate struct {
	s system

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
	return sprintf("%d", health)
}

func printStatusbar(gs *gamestate) {
	gs.s.println(sprintf(
		"%s's health:%s | %s's health:%s | level:%d",
		gs.players[0], statusbarHealthString(gs, gs.healths[0]),
		gs.players[1], statusbarHealthString(gs, gs.healths[1]),
		gs.level+1,
	))
	gs.s.println(sprintf(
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
				options = append(options, sprintf("%s (%d)", bonusNames[bonusType], bonus))
			}
		}
		if len(options) == 0 {
			gs.s.println("у вас нет бонусов")
			return
		}

		gs.s.clear()
		printStatusbar(gs)
		choose := gs.s.pick(gs.players[gs.currentPlayer].String()+", выбери бонус:",
			append(options,
				"вернуться",
				"справка",
			)...)
		switch choose {
		case len(options):
			gs.s.clear()
			return
		case len(options) + 1:
			gs.s.println("Лупа        позволяет посмотреть, какой патрон сейчас заряжен")
			gs.s.println("Сигареты    добавляют одно очко здоровья")
			gs.s.println("Банка пива  позволяет выстрелить в воздух")
			gs.s.println("Ножовка     отрезает часть дула, позволяя нанести двойной урон")
			gs.s.println("Наручники   противник пропускает ход")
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
		gs.s.println("\033[31mбоевой\033[0m")
		gs.mood = mood1
	} else {
		gs.s.println("\033[31mхолостой\033[0m")
		gs.mood = mood0
	}
	gs.bonuses[gs.currentPlayer][bonusLens]--

	gs.s.sleep(2)
}

func handcuffs(gs *gamestate) {
	if gs.isHandcuffsStatusLocked || gs.isHandcuffsStatusLastLocked {
		gs.s.println(gs.players[gs.nextPlayer].String() + " уже закован в наручники")
	} else {
		gs.isHandcuffsStatusLocked = true
		gs.bonuses[gs.currentPlayer][bonusHandcuffs]--
		gs.s.println(gs.players[gs.currentPlayer].String() + " заковал " + gs.players[gs.nextPlayer].String() + " в наручники")
	}

	gs.s.sleep(2)
}

func beer(gs *gamestate) {
	gs.s.println(gs.players[gs.currentPlayer].String() + " выпил пиво")
	gs.s.sleep(2)
	gs.s.println(gs.players[gs.currentPlayer].String() + " стреляет")
	gs.s.sleep(2)

	if gs.gun[gs.counter] == bulletReal {
		gs.s.println("\033[31mбах\033[0m")
		gs.bullets--
	} else {
		gs.s.println("\033[32mщёлк\033[0m")
	}
	gs.bonuses[gs.currentPlayer][bonusBeer]--
	gs.counter++
	gs.gunlen--
	if gs.counter > gs.guncap-1 {
		magazinregen(gs)
	}
	gs.damage = 1

	gs.s.sleep(2)
}

func cigarette(gs *gamestate) {
	gs.bonuses[gs.currentPlayer][bonusCigarette]--
	gs.s.println(gs.players[gs.currentPlayer].String() + " покурил")

	gs.s.sleep(2)

	if gs.healths[gs.currentPlayer] == 1 && gs.level == 2 {
		gs.s.clear()
		printStatusbar(gs)

		gs.s.println("здоровье не восполенено")

		gs.s.sleep(2)
		gs.s.clear()
	} else {
		if gs.healths[gs.currentPlayer] < 7 {
			gs.healths[gs.currentPlayer]++
		}
	}
}

func saw(gs *gamestate) {
	gs.bonuses[gs.currentPlayer][bonusSaw]--
	gs.s.println(gs.players[gs.currentPlayer].String() + " сделал обрез")
	gs.damage = 2

	gs.s.sleep(2)
}

func winnerqualifier(gs *gamestate, winner, target playerIndex) {
	if target == 1 {
		gs.s.println(gs.players[gs.currentPlayer].String() + " стреляет в себя")
		if gs.gun[gs.counter] == bulletReal {
			playerchanger(gs)
		}
	} else {
		gs.s.println(gs.players[gs.currentPlayer].String() + " стреляет в " + gs.players[gs.nextPlayer].String())
	}
	if gs.gun[gs.counter] == bulletBlank {
		gs.s.println("\033[32mщёлк\033[0m")
		gs.s.sleep(1)
		return
	} else {
		gs.s.println("\033[31mбах\033[0m")
		gs.s.sleep(1)
	}

	gs.bullets--
	if winner == gs.currentPlayer {
		gs.healths[gs.nextPlayer] -= gs.damage
	} else {
		gs.healths[gs.currentPlayer] -= gs.damage
	}
	if gs.healths[0] < 1 || gs.healths[1] < 1 {
		gs.isGameover = true
		gs.s.println("Выиграл " + gs.players[winner].String() + "!")
		gs.s.sleep(3)
	}
}

func playerchanger(gs *gamestate) {
	gs.currentPlayer, gs.nextPlayer = gs.nextPlayer, gs.currentPlayer
	gs.isHandcuffsStatusLastLocked = false
	gs.isHandcuffsStatusLocked = false
}

func dealer(gs *gamestate) {
	gs.mood = mood0
	replics := [...]string{"хм", "интересно!", "..."}
	gs.s.println(gs.players[gs.currentPlayer].String() + replics[gs.s.randintn(len(replics))])
	gs.s.sleep(1)
	if gs.bullets == 0 {
		gs.mood = mood2
	}
	chance := 100 * gs.bullets / gs.gunlen
	rnd := chance + (gs.s.randintn(100)+1)*(100-chance)/100
	const moodchangerplank = 95
	if rnd > moodchangerplank {
		gs.mood = mood1
	}

	if gs.mood != mood2 {
		if gs.bonuses[gs.currentPlayer][bonusLens] != 0 && gs.mood == mood1 {
			lens(gs)
		}
		for gs.bonuses[gs.currentPlayer][bonusCigarette] != 0 {
			cigarette(gs)
		}
		if gs.bonuses[gs.currentPlayer][bonusHandcuffs] != 0 && !gs.isHandcuffsStatusLastLocked && !gs.isHandcuffsStatusLocked {
			if gs.s.randintn(2) == 1 {
				handcuffs(gs)
				gs.mood = mood1
			}
		}
		if gs.bonuses[gs.currentPlayer][bonusSaw] != 0 && gs.mood == mood1 && gs.healths[gs.currentPlayer] > 1 {
			saw(gs)
		}
		if gs.bonuses[gs.currentPlayer][bonusBeer] != 0 {
			if gs.s.randintn(2) == 1 && gs.mood == mood1 {
				beer(gs)
			}
		}
	}

	gs.s.clear()
	printStatusbar(gs)

	const plank = 80
	var target playerIndex
	if rnd > plank && gs.mood == mood0 || gs.mood == mood1 {
		target = 2
		gs.s.println(gs.players[gs.currentPlayer].String() + ", ты готов умереть?")
	} else {
		target = 1
		gs.s.println(gs.players[gs.currentPlayer].String() + ", попытаем удачу?")
	}

	gs.s.sleep(1.5)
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

	for i := 0; i < gs.bullets; i++ {
		gs.gun[i] = bulletReal
	}
	for i := gs.bullets; i < gs.gunlen; i++ {
		gs.gun[i] = bulletBlank
	}
	{
		// Fisher-Yates shuffle: https://en.wikipedia.org/wiki/Fisher%E2%80%93Yates_shuffle
		i := len(gs.gun) - 1
		for ; i > 0; i-- {
			j := int(gs.s.randintn(i + 1))
			gs.gun[i], gs.gun[j] = gs.gun[j], gs.gun[i]
		}
	}

	gs.s.clear()
	printStatusbar(gs)
	gs.s.println(sprintf(
		"%d боевых %d холостых",
		gs.bullets, gs.gunlen-gs.bullets,
	))
	gs.s.sleep(3)
	gs.s.clear()

	// bonus giver
	for playerI := 0; playerI < 2; playerI++ {
		bonussumcounter := 0
		for _, n := range gs.bonuses[playerI] {
			bonussumcounter += int(n)
		}

		// bonus generator
		for i := 0; i < gs.level*2-bonussumcounter; i++ {
			gs.bonuses[playerI][gs.s.randintn(int(bonusCOUNT))]++
		}
	}
}

func run(s system) {
	s.clear()

	firstPlayerName := s.readString("Первый участник, представьтесь")
	secondPlayerName := s.readString("Второй участник, представьтесь")
	s.clear()

	// levels loop
	for level := 0; level < 3; level++ {
		health := 2 + level
		gs := gamestate{
			s:             s,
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
			gun: make([]bullet, 999),
			players: [2]player{
				{firstPlayerName, 31},
				{secondPlayerName, 32},
			},
			mood: mood0,
			// not initialized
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
	run(realSystem{})
}
