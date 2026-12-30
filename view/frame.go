package view

import "github.com/openkakutou/lifebar"

// seat is what a layout slot draws: one fighter's bars.
type seat struct {
	name            string
	health, lifeMax int
	power           PowerLevel
	sheet           int
	guard, stun     Gauge
	redLife         int
	redOn           bool
	hit             HitState
	hidden          Parts
}

// member is a character of a Turns side, waiting or fought.
type member struct {
	name  string
	sheet int
}

// sideFrame is what a side's slots draw. Slot k of side s is the layout's
// player 2k+s+1.
type sideFrame struct {
	team   Team
	layout lifebar.TeamLayout
	// bars are the slots drawn, count of them: a Simul or Tag side's members
	// in order, a Single or Turns side's fighter on the field.
	bars  [MaxTeamSize]seat
	count int
	// sharedPower says the side's members draw on one power, shown by the first.
	sharedPower bool
	// members are a Turns side's characters in order (size of them), the first
	// out of them out of the fight; the next is on the field.
	members   [MaxTeamSize]member
	size, out int
}

// hides reports a part of the side left out: its first fighter says it.
func (sf *sideFrame) hides(part Parts) bool { return sf.bars[0].hidden.has(part) }

// frame is everything the bars draw: the sides' slots, and the life meters
// by slot, which keep their state from frame to frame.
type frame struct {
	sides  [2]sideFrame
	meters [MaxPlayers]lifebar.Meter
	// timerAge is how many ticks the timer's counter has been stepped.
	timerAge int
	// noTime leaves the timer out.
	noTime bool
}

// healthOf is the life of the fighter in slot.
func (fr *frame) healthOf(slot int) int {
	sf := &fr.sides[SideOfSlot(slot)]
	member := MemberOfSlot(slot)
	if member >= sf.count {
		return 0
	}
	return sf.bars[member].health
}

// teammate is a Turns teammate's place: its member and where it is drawn.
type teammate struct {
	pos    [2]int
	member int
	ko     bool
}

// teammates are the Turns teammates a side shows, the furthest first, as Ikemen
// GO draws them (FightScreenFace.drawTeammates, fightscreen.go:2024): from
// pos, spacing further for each, the members after the one on the field and
// then the ones that left, which koHide hides.
func (sf *sideFrame) teammates(koHide bool, pos, spacing [2]int) (out [MaxTeamSize]teammate, count int) {
	visible := sf.size - 1
	if koHide {
		visible -= sf.out
	}
	if visible <= 0 {
		return out, 0
	}
	x := pos[0] + spacing[0]*(visible-1)
	y := pos[1] + spacing[1]*(visible-1)
	for j := visible - 1; j >= 0; j-- {
		i := (j + sf.out + 1) % sf.size
		if i == sf.out {
			i = (i + 1) % sf.size
		}
		out[count] = teammate{pos: [2]int{x, y}, member: i, ko: i < sf.out}
		count++
		x -= spacing[0]
		y -= spacing[1]
	}
	return out, count
}

// collect reads s into v's frame: for each side, its layout and the fighters
// its slots show (the member on the field for a Turns side).
func (v *View) collect(s *State) {
	for side := range v.fr.sides {
		sf := &v.fr.sides[side]
		in := &s.Sides[side]
		if in.Team != sf.team || sf.layout.Life == nil {
			sf.team = in.Team
			sf.layout = v.layoutOf(in.Team)
		}
		sf.count = 1
		sf.size, sf.out = 0, 0
		sf.sharedPower = false
		switch in.Team.Mode {
		case lifebar.Simul, lifebar.Tag:
			sf.count = min(in.Team.Size, MaxTeamSize, (len(sf.layout.Life)-side+1)/2)
			sf.sharedPower = in.SharedPower
		case lifebar.Turns:
			sf.size = min(in.Team.Size, MaxTeamSize)
			sf.out = in.Out
			for i := range sf.size {
				sf.members[i] = member{name: in.Members[i].Name, sheet: in.Members[i].Sheet}
			}
		}
		for k := range sf.count {
			f := &in.Fighters[k]
			sf.bars[k] = seat{
				name: f.Name, health: f.Life, lifeMax: f.LifeMax, power: f.Power, sheet: f.Sheet,
				guard: f.Guard, stun: f.Stun, redLife: f.RedLife, redOn: f.RedLifeOn, hit: f.Hit, hidden: f.Hidden,
			}
		}
	}
}
