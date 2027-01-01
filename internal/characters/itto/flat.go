package itto

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AratakiItto, newFlat, "e25de4fbdb1f54ff") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 27
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		normal    int // where the combo goes on after a dash or a skill
		slash     SlashType
		str       int // stacks of superlative superstrength
		a1, spent int
		cast      int // frame of the last burst
		c4, c6    bool
		look      attributes.Stats
		atk       float64
		slashing  bool // a slash reads its attack speed right now
		cur       SlashType
		windup    int
		speed     float64
	}{slash: InvalidSlash, cast: -1})
	var (
		buff    = s.Key(burstBuffKey)
		speedK  = s.Key(burstAtkSpdKey)
		partICD = s.Key(particleICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a == action.ActionSkill && (k == "travel" || k == "ushihit") || a == action.ActionBurst && k == "prestack" {
				continue
			}
			flat.Refuse("itto %v[%v]", a, k)
		}
	}
	number := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	c.Fields = map[string]func() int{
		"tags." + strStackKey: func() int { return st.str },
		"will-c6-proc":        func() int { return number(st.c6) },
		"slash.current":       func() int { return int(st.slash) },
		"slash.next":          func() int { return int(st.slash.Next(st.str, st.c6)) },
	}
	for k, v := range map[string]SlashType{"idle": InvalidSlash, "saichi": SaichiSlash, "left": LeftSlash, "right": RightSlash, "final": FinalSlash} {
		c.Fields["slash-type."+k] = func() int { return int(v) }
	}
	c.Stam = func(a action.Action) float64 {
		if a != action.ActionCharge {
			return -1
		}
		if st.str > 0 {
			return 0
		}
		return 20
	}
	c.Infuse = func(ai *flat.Info) {
		switch ai.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagPlunge, attacks.AttackTagExtra:
			if c.StatModIsActive(buff) {
				ai.Element = attributes.Geo
			}
		}
	}
	c.Invalid = func(next action.Action) error {
		if next != action.ActionCharge {
			return nil
		}
		if _, last := s.LastAction(); last == action.ActionAttack && c.NormalCounter == 0 && st.str == 0 {
			return player.ErrInvalidChargeAction
		}
		if st.slash == SaichiSlash && st.slash.Next(st.str, st.c6) == SaichiSlash {
			return fmt.Errorf("%v: Saichi Slash into Saichi Slash is invalid", c.Base.Key.String())
		}
		return nil
	}
	gain := func(n int) {
		old := st.str
		st.str = max(min(old+n, 5), 0)
		if st.str < old {
			st.spent++
		}
	}
	fnGain := flat.Fn(gain)
	calm := func() { st.slash, st.a1, st.spent = InvalidSlash, 0, 0 }
	inBurst := func() int { return number(c.StatModIsActive(buff)) }

	// attack, without and with the burst
	var normals [2][normalHitNum]flat.Info
	for b := range normals {
		for n := range normals[b] {
			off, box := info.Point{Y: attackOffsets[b][n]}, attackHitboxes[b][n]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			normals[b][n] = flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				PoiseDMG:           attackPoiseDMG[n],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][c.TalentAttack()],
				HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
				HitlagFactor:       0.01,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(ap),
			}
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		switch s.State() {
		case action.DashState, action.SkillState:
			c.NormalCounter = st.normal
		}
		n, b := c.NormalCounter, inBurst()
		s.QueueAttack(&normals[b][n], attackHitmarks[n], attackHitmarks[n])
		switch n {
		case 1:
			gain(1)
		case 3:
			gain(2)
		default:
			gain(b)
		}
		state := attack0Stacks
		if st.str > 0 {
			state = attack1PlusStacks
		}
		a := c.NormalAnim(attackFrames[state], attackHitmarks[n])
		c.AdvanceNormal()
		st.normal = c.NormalCounter
		return a
	}
	// the combo goes on only after an attack or a skill
	keep := func() {
		if _, last := s.LastAction(); last != action.ActionAttack && last != action.ActionSkill {
			st.normal = 0
		}
	}
	dash := c.Dash
	c.Dash = func(p flat.Params) flat.Anim {
		keep()
		return dash(p)
	}

	// charge
	var slashes [2][EndSlashType]flat.Info
	for b := range slashes {
		for x := range EndSlashType {
			off, box := info.Point{Y: chargeOffsets[b][x]}, chargeHitboxes[b][x]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               x.String(true),
				AttackTag:          attacks.AttackTagExtra,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagHaltFrames:   0.10 * 60,
				HitlagFactor:       0.01,
				CanBeDefenseHalted: true,
			}
			switch x {
			case SaichiSlash:
				ai.PoiseDMG = 120
				ai.Mult = saichiSlash[c.TalentAttack()]
			case FinalSlash:
				ai.PoiseDMG = 143.4
				ai.Mult = akFinal[c.TalentAttack()]
			default:
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
				ai.Mult = akCombo[c.TalentAttack()]
			}
			ai.At = s.Pattern(ap)
			slashes[b][x] = ai
		}
	}
	windup := func(prev, cur SlashType) int {
		switch s.State() {
		case action.NormalAttackState:
			switch cur {
			case SaichiSlash:
				switch c.NormalCounter - 1 {
				case 0:
					return 14
				case 1, 2:
					return 21
				}
			case LeftSlash, FinalSlash:
				return 10
			}
		case action.ChargeAttackState:
			switch cur {
			case SaichiSlash:
				if prev == FinalSlash {
					return 14
				}
			case LeftSlash:
				switch prev {
				case SaichiSlash, FinalSlash:
					return 17
				case RightSlash:
					return 28
				}
			case FinalSlash:
				switch prev {
				case SaichiSlash, FinalSlash:
					return 17
				case LeftSlash, RightSlash:
					return 25
				}
			}
		case action.SkillState:
			switch cur {
			case SaichiSlash:
				return 14
			case LeftSlash, FinalSlash:
				return 17
			}
		case action.PlungeAttackState:
			switch cur {
			case SaichiSlash:
				return 11
			case LeftSlash, FinalSlash:
				return 10
			}
		}
		return 0
	}
	after := func(next action.Action) int {
		f := chargeFrames[st.cur][next]
		if next == action.ActionCharge && st.cur.Next(st.str, st.c6) == FinalSlash {
			switch st.cur {
			case LeftSlash:
				f = 60
			case RightSlash:
				f = 32
			}
		}
		return frames.AtkSpdAdjust(f-st.windup, st.speed)
	}
	removed := func(next action.AnimationState) {
		if next != action.ChargeAttackState {
			calm()
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		prev := st.slash
		cur := prev.Next(st.str, st.c6)
		st.slash = cur
		first := prev != LeftSlash && prev != RightSlash
		if first {
			st.a1, st.spent = 0, 0
		}
		skip := windup(prev, cur)
		ai := slashes[inBurst()][cur]
		if cur == LeftSlash || cur == RightSlash {
			halt := 0.03
			ai.PoiseDMG = 81.7
			switch st.spent {
			case 0:
				ai.PoiseDMG = 143.4
				halt = 0.07
			case 1:
				halt = 0.05
			}
			ai.HitlagHaltFrames = halt * 60
		}
		if cur != SaichiSlash && asc >= 4 {
			ai.FlatDmg = c.TotalDef() * 0.35
		}
		s.QueueAttack(&ai, 0, chargeHitmarks[cur]-skip)
		if !st.c6 {
			gain(-1)
		}
		if cur == SaichiSlash && asc >= 1 {
			st.a1 = 0
		}
		st.slashing = true
		st.speed = c.Stat(attributes.AtkSpd)
		st.slashing = false
		if (cur == LeftSlash || cur == RightSlash) && asc >= 1 {
			st.a1 = min(st.a1+1, 3)
		}
		st.cur, st.windup = cur, skip
		st.c6 = cons >= 6 && s.Rand.Float64() < 0.5
		return flat.Anim{
			Fn:        after,
			Length:    chargeFrames[cur][action.InvalidAction] - skip,
			CanQueue:  chargeHitmarks[cur] - skip,
			State:     action.ChargeAttackState,
			OnRemoved: removed,
			Segmented: !first,
		}
	}
	// the plunge under the burst of Xianyun
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})
	lowB, highB := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadiusB, Poise: lowPlungePoiseDMGB, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadiusB, Poise: highPlungePoiseDMGB, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if inBurst() > 0 {
			return lowB(p)
		}
		return low(p)
	}
	c.HighPlunge = func(p flat.Params) flat.Anim {
		if inBurst() > 0 {
			return highB(p)
		}
		return high(p)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Masatsu Zetsugi: Akaushi Burst!",
		AttackTag:        attacks.AttackTagElementalArt,
		ICDTag:           attacks.ICDTagElementalArt,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         250,
		Element:          attributes.Geo,
		Durability:       25,
		Mult:             skill[c.TalentSkill()],
		HitlagHaltFrames: 0.02 * 60,
		HitlagFactor:     0.01,
		IsDeployable:     true,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5)),
	}
	site := s.NewSite(s.Target().Pos(), s.Player().Direction())
	gone := flat.Fn(func(int) { gain(1) })
	var ushi [4]flat.CB // by the hits it takes
	for hits := range ushi {
		ushi[hits] = func(*flat.Hit) {
			s.Build(flat.Construct{Type: construct.GeoConstructIttoSkill, Key: s.F, Expiry: s.F + 6*60, At: site, Over: gone}, true)
			limit, next := 6-2*(hits-1), 0
			for i := range hits {
				at := s.Rand.Intn((limit+2*i)*60-next) + next
				s.After(fnGain, 1, at)
				next = at + 2*60
			}
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, true)
		n := 3.0
		if s.Rand.Float64() < 0.50 {
			n = 4
		}
		s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		keep()
		travel, ok := p["travel"]
		if !ok {
			travel = 4
		}
		s.After(fnGain, 1, skillRelease+travel)
		s.QueueAttack(&aiSkill, skillRelease, skillRelease+travel, ushi[min(max(p["ushihit"], 0), 3)], particle)
		c.SetCDWithDelay(action.ActionSkill, 600, skillRelease)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	c4 := s.StatMods("itto-c4", 10*60, true, []attributes.Stat{attributes.ATKP, attributes.DEFP}, func(int) float64 { return 0.2 })
	calmDown := func() {
		if !st.c4 {
			return
		}
		st.c4 = false
		for _, x := range s.Chars {
			c4(x)
		}
	}
	over := flat.Fn(func(src int) {
		if src == st.cast {
			calmDown()
		}
	})
	c1 := flat.Fn(func(int) {
		gain(2)
		for i := 60; i <= 120; i += 30 {
			c.QueueTask(fnGain, 1, i)
		}
	})
	geo := 0
	c2 := flat.Fn(func(int) {
		c.AddEnergy(float64(geo) * 6)
		c.ReduceCD(action.ActionBurst, geo*(1.5*60))
	})
	atk := flat.StatMod{Key: buff, Dur: burstDuration, Hitlag: true, Stat: attributes.ATK, Extra: true, Fn: func() float64 { return st.atk }}
	speed := flat.StatMod{Key: speedK, Dur: burstDuration, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return 0.10
		}
		return 0
	}}
	c.Burst = func(p flat.Params) flat.Anim {
		if p["prestack"] != 0 && s.State() == action.NormalAttackState && c.NormalCounter == 1 {
			gain(1)
		}
		look := flat.Info{ActorIndex: c.Index}
		c.Snapshot(&look, &st.look) // of no use, but it forgets the buffs that are over
		st.atk = defconv[c.TalentBurst()] * (c.NonExtraStat(attributes.BaseDEF)*(1+c.NonExtraStat(attributes.DEFP)) + c.NonExtraStat(attributes.DEF))
		c.AddStatMod(atk)
		c.AddStatMod(speed)
		if cons >= 1 {
			s.After(c1, 0, 75)
		}
		if cons >= 2 {
			s.After(c2, 0, 9)
		}
		st.cast = s.F
		if cons >= 4 {
			st.c4 = true
			c.QueueTask(over, s.F, burstDuration)
		}
		c.SetCD(action.ActionBurst, 1080)
		c.ConsumeEnergy(1)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			c.AddStatMod(flat.StatMod{Key: s.Key("itto-a1"), Dur: -1, Stat: attributes.AtkSpd, Fn: func() float64 {
				if !st.slashing || s.State() != action.ChargeAttackState {
					return 0
				}
				return 0.10 * float64(st.a1)
			}})
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && c.StatModIsActive(buff) {
				c.DeleteStatMod(buff)
				c.DeleteStatMod(speedK)
				calmDown()
			}
		})
		s.OnExec(func(_ int, a action.Action) {
			if a != action.ActionCharge {
				calm()
			}
		})
		for _, x := range s.Chars {
			if x.Base.Element == attributes.Geo && geo < 3 {
				geo++
			}
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key("itto-c6"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagExtra {
					h.Stats[attributes.CD] += 0.7
				}
			})
			s.OnStart(func() { st.c6 = s.Rand.Float64() < 0.5 })
		}
	}
}
