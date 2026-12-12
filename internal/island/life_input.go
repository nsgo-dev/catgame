package island

import "math"

func (g *game) lifeKey(k string) bool {
	if g.wheel {
		switch k {
		case "t", "enter", "e":
			g.emote(g.gesture)
		case "escape":
			g.wheel, g.heldWheel = false, false
		case "a", "left", "up", "w":
			g.gesture = (g.gesture + len(actions) - 1) % len(actions)
		case "d", "right", "down", "s":
			g.gesture = (g.gesture + 1) % len(actions)
		default:
			if len(k) == 1 && k[0] >= '1' && k[0] <= '9' {
				g.emote(int(k[0] - '1'))
			}
		}
		return true
	}
	if g.book {
		if !g.friends && k == "y" {
			g.enterTown()
			return true
		}
		if !g.friends && k == "k" {
			g.book = false
			g.startArena(yard)
			g.openCafe()
			return true
		}
		if !g.friends && k == "n" {
			g.book = false
			g.trackIncident()
			return true
		}
		if g.friends {
			switch k {
			case "escape":
				g.friends = false
			case "l":
				g.book, g.friends = false, false
			case "1", "2", "3":
				g.makeFriend(int(k[0] - '1'))
			}
			return true
		}
		switch k {
		case "escape", "l":
			g.book = false
		case "a", "left":
			g.page = (g.page + 11) % 12
		case "d", "right":
			g.page = (g.page + 1) % 12
		case "w", "up":
			g.page = (g.page + 8) % 12
		case "s", "down":
			g.page = (g.page + 4) % 12
		case "enter", "e":
			g.visitPage()
		}
		return true
	}
	if g.play != nil {
		if g.play.cafe {
			g.cafeKey(k)
			return true
		}
		if g.play.mode == springs {
			g.townKey(k)
			return true
		}
		if g.play.mode == excursion {
			g.tripKey(k)
			return true
		}
		if g.play.mode == yard && !g.play.editing {
			if k == "k" {
				g.openCafe()
				return true
			}
			if k == "y" {
				g.enterTown()
				return true
			}
			return g.homeKey(k)
		}
		return false
	}
	if g.paused() {
		return false
	}
	if g.soaring > 0 || g.leapTicks > 0 {
		return true
	}
	if g.perch != 0 || g.hidden {
		if k == "space" || k == "escape" {
			if g.hidden {
				g.hidden = false
			} else {
				g.climb(true)
			}
		} else if k == "g" {
			g.mischief()
		}
		return true
	}
	if g.stalking {
		if k == "escape" {
			g.stalking, g.holding, g.chargeTicks = false, false, 0
		}
		return true
	}
	switch k {
	case "y":
		g.enterTown()
	case "n":
		g.trackIncident()
	case "k":
		g.startArena(yard)
		g.openCafe()
	case "l":
		g.book = true
		g.performing = 0
		g.hover = ""
	case "t":
		if !g.jump.air {
			g.wheel = true
			g.performing = 0
			g.gesture = 0
		}
	case "g":
		if !g.jump.air {
			g.mischief()
		}
	case "r":
		if !g.jump.air && g.fishing == 0 {
			g.stalking = true
			g.dash = 0
			g.sound(stalkCue)
		}
	case "p":
		if g.friendID() < 0 {
			g.say("L 猫生手账 · 先邀请伙伴同行")
			break
		}
		if g.fetch == 0 {
			g.toy = g.landingNear(g.Pos.along(g.dir, 58))
			g.fetch = 158
			g.reply = 0
			g.action(placeCue)
		}
	default:
		return false
	}
	return true
}
func (g *game) visitPage() {
	if g.page == 2 {
		g.friends = true
		return
	}
	g.book = false
	g.fishing, g.performing = 0, 0
	switch g.page {
	case 0, 1:
		g.resetMotion()
		g.jump = jumpState{}
		g.orbit = orbit{pitch: meadowPitch, distance: defaultDistance}
		g.dir = point{0, -1}
		if g.page == 0 {
			g.Pos = point{851, 695}
			g.say("G 登树 · 沿栅栏和矮墙跃上屋顶，往东可捣蛋")
		} else {
			g.Pos = point{971, 654}
			g.say("按住 R 潜行，靠近猎物再松开扑击")
		}
	case 3:
		g.startArena(yard)
	default:
		g.startTrip(g.page)
	}
}
func (g *game) pickAction(x, y float32) bool {
	dx, dy := float64(x-648), float64(y-398)
	if math.Hypot(dx, dy) < 62 {
		return false
	}
	n := float64(len(actions))
	g.gesture = int(math.Round(math.Atan2(dx, -dy)*n/(2*math.Pi))+n) % len(actions)
	return true
}
func (g *game) lifeClick(x, y float32) string {
	if g.wheel {
		if g.pickAction(x, y) {
			return "enter"
		}
		return "escape"
	}
	if g.book {
		if !g.friends && y >= 665 && y <= 730 {
			if x >= 962 {
				return "y"
			}
			if x >= 746 {
				return "k"
			}
			if x >= 532 {
				return "n"
			}
		}
		if x >= 1124 && y < 148 {
			return "escape"
		}
		if g.friends {
			if x >= 195 && x < 1101 && y >= 246 && y <= 602 {
				return []string{"1", "2", "3"}[int(x-195)/302]
			}
		} else if x >= 133 && x < 1165 && y >= 172 && y < 652 {
			g.page = int(y-172)/160*4 + int(x-133)/258
			return "enter"
		}
		return ""
	}
	if g.play != nil {
		if g.play.cafe {
			if x > 1090 && y < 116 {
				return "escape"
			}
			if y > 465 && y < 575 && x >= 779 && x < 1219 {
				return []string{"1", "2", "3", "4"}[int(x-779)/110]
			}
			if x > 788 && y > 628 && y < 718 {
				return "e"
			}
			return ""
		}
		if g.play.mode == springs {
			if x > 1100 && y < 112 {
				return "escape"
			}
			if y > 683 {
				return "e"
			}
			return ""
		}
		if g.play.mode == yard {
			if !g.play.editing && x > 1012 && y > 490 && y < 598 {
				if y < 543 {
					return "k"
				}
				return "y"
			}
			if g.play.editing {
				if y > 715 && y < 773 && x > 1055 && x < 1254 {
					return "z"
				}
				if y > 699 && y < 784 && x > 743 && x < 1029 {
					if x < 888 {
						return "r"
					}
					return "t"
				}
				if x >= 893 && x < 1235 && y >= 422 && y < 493 {
					g.play.choice = 7 + int(x-893)/114
					return "select"
				}
			}
		}
		if g.play.mode == excursion {
			if y < 108 && x > 1110 {
				return "escape"
			}
			if g.play.finished || g.play.paused {
				if y > 445 && y < 521 {
					if x < 548 {
						return "l"
					}
					if x > 748 {
						return "leave"
					}
					return "enter"
				}
				return ""
			}
			if y > 680 {
				return "e"
			}
			return ""
		}
		if g.play.mode == yard && !g.play.editing && x > 1012 && y >= 147 && y < 435 {
			return []string{"g", "1", "2", "3", "4", "5"}[int(y-147)/48]
		}
		return ""
	}
	if !g.paused() && g.IslandEvent != 0 && x >= 31 && x <= 312 && y >= 265 && y <= 333 {
		return "n"
	}
	if !g.paused() && x >= 1014 && x <= 1270 && y >= 590 && y <= 648 {
		if x < 1162 {
			return "l"
		}
		return "t"
	}
	if _, prompt := g.nearby(); prompt != "" && !g.paused() && x >= 474 && x < 822 && y >= 565 && y <= 608 {
		return "g"
	}
	return ""
}
