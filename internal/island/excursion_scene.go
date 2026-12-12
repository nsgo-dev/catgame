package island

import "math"

type stageObject func(name string, p point, y, scale float64, angle float32)
type stageGlow func(name string, p point, y, radius float64)

func (g *game) homeScene(place stageObject) {
	a := g.play
	if a.indoor {
		place("lifeRoom", point{}, 0, 1, 0)
	}
	bed, pond := point{-60, -88}, point{60, -88}
	place("lifeBed", bed, .03, 1, 0)
	if g.MintReady != 0 {
		for i := range 3 {
			place("lifeHerb", bed.offset(float64(i-1)*12, 0), .77, 1.13-.036*float64(max(0, g.MintReady-g.GardenTime)), float32(i))
		}
	}
	place("lifeTub", pond, .06, 1.13, 0)
	for _, x := range []float64{-107, 107} {
		place("catLamp", point{x, -92}, 1.62, .93, 0)
		place("catDaisies", point{x, 43}, .03, .84, 0)
		if a.indoor {
			place("catPerch", point{x, -40}, .04, 1.08, 0)
		}
	}
	if a.indoor {
		place("catRose", point{0, -93}, .06, 1.18, 0)
		for i := range 4 {
			place("lifeLights", point{float64(i*62 - 93), -117}, 2.08, 1.92, 0)
		}
	}
	if g.FishReady > 0 {
		for i := range 2 {
			t := float64(g.tick)*.027 + float64(i)*math.Pi
			place("fish", pond.offset(12*math.Sin(t), 8*math.Cos(t)), .78, .29-float64(max(0, g.FishReady-g.GardenTime))*.005, float32(t))
		}
	}
	if a.fishPlay > 0 {
		place("catYarn", point{-67, 2}, .05, 1, 0)
	}
	if a.hosting {
		place("catSnack", point{38, 61}, .05, .83, 0)
	}
}
func (g *game) tripScene(place stageObject, glow stageGlow) float64 {
	a := g.play
	t := float64(a.elapsed) / 60
	if a.page == sail {
		for i, p := range ports {
			place("gardenDeck", p, -.31, .23, 0)
			place([]string{"tree1", "tree3", "tree5"}[i], p, -.29, .55, 0)
			place("catLamp", p.offset(-19, 9), -.24, .63, 0)
			if i == a.count {
				glow("sunRing", p, .06, 43)
			}
		}
		for i := range 2 {
			p := a.storm(i)
			glow("coralRing", p, .02, 26)
			for j := range 7 {
				angle := t*4 + float64(j)*1.24
				q := p.offset(float64(3+j*3)*math.Cos(angle), float64(3+j*3)*math.Sin(angle))
				place("fxFoam", q, float64(j)*.37, .15+.027*float64(j), float32(angle))
				place("lifePool", p, float64(j)*.36, .41+.18*float64(j), float32(angle))
			}
		}
		if a.count == 3 {
			p := a.whale()
			place("catWhale", p, -.52+.28*math.Sin(t*3), 1.38, float32(-t*.47))
			glow("mintRing", p, .05, 53)
			for i := range 5 {
				place("fxFoam", p, 1.6+math.Mod(t*2+float64(i)*.41, 2), .14, 0)
			}
		}
		wave := .08 * math.Sin(t*3)
		place("catSkiff", a.at, -.69+wave, 1.22, heading(g.dir))
		return .24 + wave
	}
	place("sandbar", point{}, 0, 1, 0)
	if a.page == market || a.page == fireworks {
		for i := range 16 {
			theta := float64(i) * math.Pi / 8
			p := point{145 * math.Sin(theta), 145 * math.Cos(theta)}
			place("lifeLights", p, .02, 1.77, float32(theta))
			place("catLamp", p, .11, .8, 0)
		}
	}
	if a.page == grotto || a.page == hollow || a.page == blossom {
		for i := range 58 {
			arg := float64(i) * 2.398
			rad := 75 + float64(i*47%78)
			p := point{rad * math.Cos(arg), rad * math.Sin(arg)}
			switch a.page {
			case hollow:
				place("lifeHerb", p, .04, .45+.22*math.Sin(arg), float32(arg))
				if i%3 == 0 {
					place("fxGold", p, 1.02+.45*math.Sin(t+arg), .068, 0)
				}
			case grotto:
				if i%2 == 0 {
					place("lifeCoral", p, .03, .43+rad*.005, float32(arg))
				}
				place("fxFoam", p, math.Mod(t+arg, 3.13), .082, 0)
			case blossom:
				place("lifePetal", p, .05, .86, float32(arg))
			}
		}
	}
	if a.page == mine {
		for i := range 3 {
			place("lifeTimber", point{float64(i-1) * 82, -108 + float64((i-1)*(i-1))*28}, 0, 1.42, 0)
		}
	}
	switch a.page {
	case hollow, mine, grotto:
		gem := pages[a.page].art
		for i := range 23 {
			angle := float64(i) * 2 * math.Pi / 23
			p := point{160 * math.Sin(angle), 160 * math.Cos(angle)}
			k := 1.53 + .43*math.Cos(angle*6)
			if p.Y > 77 {
				k *= .51
			}
			name := "stone"
			if a.page == hollow {
				name = "tree0"
				k *= .58
			}
			place(name, p, -.31, k, float32(angle))
			if i%2 == 0 {
				place(gem, p.inside(147), .02, k*.63, float32(angle))
			}
		}
		if a.stage == 0 {
			if a.page == mine {
				for _, x := range []float64{-12, 12} {
					for j := range 4 {
						place("lifeWall", point{x, float64(j*24 - 60)}, -.49, .52, math.Pi/2)
					}
				}
				place("lifeBed", a.target, .02, .76, 0)
				place(gem, a.target, .58, .8, 0)
				glow("sunRing", mineEnd, .08, 21)
			} else {
				for j, p := range shrines {
					if j < a.count {
						glow("mintRing", p, .08, 20)
						continue
					}
					place(gem, p, .11+.13*math.Sin(t*3+float64(j)), 1.09, float32(t))
					if j == a.count {
						glow("sunRing", p, .07, 26)
						if a.page == grotto {
							for i := range 5 {
								place("fxFoam", p.offset(math.Sin(t+float64(i))*12, 2), math.Mod(t+float64(i)*.6, 3), .16, 0)
							}
						}
					}
				}
			}
		} else {
			if a.stage == 1 {
				glow("coralRing", a.origin, .08, 29)
				for j := 1; j <= 7; j++ {
					glow("coralRing", a.target.along(a.aim, float64(j)*18), .06, 6)
				}
			} else {
				glow("mintRing", a.target, .08, 54)
			}
			place("catCrab", a.target, .07+.1*math.Sin(t*6), 1.18, heading(a.aim))
			place(gem, a.target, 1.87, 1.1, float32(t))
		}
	case fireworks:
		for i := range 9 {
			place("catLamp", point{float64(i-4) * 29, -83 + float64((i-4)*(i-4))*3}, 1.35+.29*math.Sin(t+float64(i)), .93, 0)
		}
		for j := range 3 {
			age := float64(a.elapsed - a.fireAt - j*10)
			if a.fireAt == 0 || age < 0 || age > 64 {
				continue
			}
			f := age / 64
			for i := range 22 {
				angle := float64(i) * math.Pi / 11
				p := point{float64(j-1)*81 + math.Sin(angle)*f*51, -34 + math.Cos(angle)*f*51}
				place([]string{"fxGold", "fxMint", "fxRed"}[j], p, 4.32+3*f*(1-f)+math.Cos(angle)*f*2.66, .32*(1-f), float32(t))
			}
		}
	case blossom:
		for i := range 9 {
			theta := float64(i)*.51 - .43
			place("tree1", point{157 * math.Cos(theta), -157 * math.Sin(theta)}, 0, .89, float32(i))
		}
		for i := range 5 {
			if a.petals[i] {
				continue
			}
			p, y := a.petal(i)
			place("catCherry", p, y+.19, 1.26, float32(t*2))
			if y < 1.17 {
				glow("sunRing", p, .07, 22)
			} else {
				glow("mintRing", p, .07, 13)
			}
		}
	case market:
		for i, p := range stalls {
			place("catStall", p, .04, 1.36, 0)
			place(foods[i], p.offset(0, 23), 1.42, 1.13, 0)
			place("catLamp", p.offset(-26, 17), 1.84, .76, 0)
			if a.cargo < 0 && a.order() == i {
				glow("sunRing", p, .12, 39)
			}
		}
		for i := range 4 {
			place("catKeeper", point{float64(i%2*2-1) * 109, 29 + float64(i/2)*42}, .32, .81, float32(i%2*2-1)*-1.34)
		}
		place("catKeeper", counter, .41, 1.1, math.Pi)
		for _, x := range []float64{-3, 3} {
			place("lifeBoot", counter.offset(x, 0), 0, 1, math.Pi)
		}
		if a.cargo >= 0 {
			glow("sunRing", counter, .08, 38)
			place(foods[a.cargo], a.at, 1.72, .74, 0)
		}
	case snowball:
		for i := range 13 {
			angle := float64(i) * .47
			place("tree5", point{159 * math.Cos(angle), 159 * math.Sin(angle)}, -.21, .64, float32(i))
		}
		glow("sunRing", snowBase, .09, 25)
		if a.count >= 3 {
			place("catSnow", snowBase, .06, 2.14, 0)
		} else {
			for j := range a.count {
				r := 1.22 - .22*float64(j)
				place("lifeSnow", snowBase, 1.17+float64(j)*1.79, r, 0)
			}
			radius := .54 + .012*float64(min(50, a.power))
			place("lifeSnow", a.target, radius, radius, 0)
		}
	}
	return .035
}
