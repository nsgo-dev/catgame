package island

import "fmt"

func (g *game) decorSlots() *[len(spots)]int {
	if g.play != nil && g.play.indoor {
		return &g.RoomDecor
	}
	return &g.Decor
}
func (g *game) tend() {
	if g.tick%60 != 0 || g.GardenTime >= max(g.MintReady, g.FishReady) {
		return
	}
	g.GardenTime++
}
func (g *game) homeLabels() [6]string {
	out := [6]string{"G   进入小屋", "1   种猫薄荷", "2   放养鱼苗", "3   做薄荷烤鱼", "4   邀请伙伴", "5   吃烤鱼"}
	if g.play.indoor {
		out[0] = "G   走到院子"
	}
	if g.MintReady > 0 {
		out[1] = "1   收获薄荷"
		if n := g.MintReady - g.GardenTime; n > 0 {
			out[1] = fmt.Sprintf("1   薄荷 · %ds", n)
		}
	}
	if g.FishReady > 0 {
		out[2] = "2   收鱼"
		if n := g.FishReady - g.GardenTime; n > 0 {
			out[2] = fmt.Sprintf("2   鱼苗 · %ds", n)
		}
	}
	if g.play.hosting {
		out[4] = "4   和伙伴玩球"
	}
	return out
}
func (g *game) homeKey(k string) bool {
	a := g.play
	switch k {
	case "g":
		a.indoor = !a.indoor
		a.at = point{0, 75}
		a.target = point{28, 69}
		a.fishPlay = 0
		g.yaw = 0
		g.pitch = .53
		g.distance = 10.8
		if a.indoor {
			g.pitch = .86
			g.distance = 16
		}
		g.action(placeCue)
	case "1":
		if g.MintReady == 0 {
			g.MintReady = g.GardenTime + 22
			a.tell("种下薄荷 · 22 秒后成熟")
		} else if g.GardenTime >= g.MintReady {
			g.Herbs += 2
			g.MintReady = 0
			a.tell("收获猫薄荷 ×2")
		} else {
			g.MintReady = max(g.GardenTime, g.MintReady-2)
			a.tell("浇水 · 提前 2 秒成熟")
		}
		g.emit(placeCue, point{-60, -88}, .76)
	case "2":
		if g.FishReady == 0 {
			g.FishReady = g.GardenTime + 32
			a.tell("放养鱼苗 · 32 秒后长大")
		} else if g.GardenTime >= g.FishReady {
			g.Trout += 2
			g.FishReady = 0
			a.tell("收获鲜鱼 ×2")
		} else {
			g.FishReady = max(g.GardenTime, g.FishReady-2)
			a.tell("喂鱼 · 提前 2 秒长大")
		}
		g.emit(splashCue, point{60, -88}, .84)
	case "3":
		if g.Herbs == 0 || g.Trout == 0 {
			a.tell("需要猫薄荷和鲜鱼各一份")
			return true
		}
		g.Herbs--
		g.Trout--
		g.Dishes++
		g.action(saveCue)
		a.tell("薄荷烤鱼出炉啦")
	case "4":
		id := g.friendID()
		if id < 0 {
			a.tell("先在 L 伙伴邀约中结伴")
			return true
		}
		if a.hosting {
			if a.fishPlay == 0 {
				a.fishPlay = 180
				g.action(placeCue)
				a.tell("去接球吧，" + errands[id].name)
			}
			return true
		}
		a.hosting = true
		g.action(callCue)
		a.tell(errands[id].name + " 来做客了")
		if g.Dishes > 0 {
			g.Dishes--
			g.greet(id)
			a.tell("一起分享薄荷烤鱼 · 好感提升")
		}
	case "5":
		if g.Dishes == 0 {
			a.tell("先做一份烤鱼吧")
			return true
		}
		g.Dishes--
		g.snack()
		g.Feast = max(g.Feast, 60*60)
		a.tell("吃饱啦 · 一分钟饱腹加成")
	default:
		return false
	}
	return true
}
func (g *game) visitorID() int {
	if g.play.hosting {
		return g.friendID()
	}
	if g.Wins[rescue] > 0 {
		return int((g.LastRescue - 1) % 3)
	}
	return -1
}
func (g *game) stepHome() {
	g.tend()
	a := g.play
	if g.visitorID() < 0 {
		return
	}
	target := a.at
	stop := 32.
	if a.fishPlay > 0 {
		a.fishPlay--
		target = point{-67, 2}
		stop = 5
		if a.target.distance(target) < 9 {
			a.fishPlay = 0
			g.greet(g.friendID())
			a.tell("接到了！好感提升")
			g.emit(catchCue, target, 0)
		}
	}
	old := a.target
	if a.target.distance(target) > stop {
		a.target = a.target.along(direction(a.target, target), 1.75)
	}
	a.guest.advance(old.distance(a.target), false)
}
