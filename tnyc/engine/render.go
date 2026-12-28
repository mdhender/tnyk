package engine

import (
	"cmp"
	"fmt"
	"strings"

	"app/tnyc/model"
)

// Render reproduces the legacy player file without consulting the world.
func (r Report) Render() string {
	var b strings.Builder
	// tnyh labels reports with the input folder, one before the result turn.
	fmt.Fprintf(&b, "T'Nyc Turn Report — Turn %d, Year %d, Lune %d\n", r.Turn-1, r.Year, r.Lune)
	for _, s := range r.Sections {
		if s.EntityID == r.PlayerID {
			fmt.Fprintf(&b, "Player: %s [%d]\n", s.Name, r.PlayerID)
			break
		}
	}
	for _, s := range r.Sections {
		b.WriteByte('\n')
		line := func(format string, args ...any) {
			fmt.Fprintf(&b, "%d:", s.EntityID)
			if format != "" {
				b.WriteByte(' ')
				fmt.Fprintf(&b, format, args...)
			}
			b.WriteByte('\n')
		}
		line("=== %s [%d] (%s) ===", s.Name, s.EntityID, s.Kind)
		if s.Kind != model.KindPlace {
			if s.LocationName == "" {
				line("Location: Place %d", s.Location)
			} else {
				line("Location: %s [%d]", s.LocationName, s.Location)
			}
		}
		if s.Kind == model.KindUnit {
			line("Unit: %d %s, Armor %d, Silver %d, Morale %d, Attitude %s", s.Count, s.Species, s.Armor, s.Silver, s.Morale, s.Attitude)
		}
		if s.Lord != 0 {
			line("Lord: %d, Loyalty: %s (%d)", s.Lord, model.LoyaltyGrade(s.Loyalty, s.IsPlayer), s.Loyalty)
		} else if s.IsPlayer {
			line("Loyalty: Player")
		}
		if s.StackParent != 0 {
			line("Stacked under: %d", s.StackParent)
		}
		if len(s.Children) > 0 {
			line("Stacked above: %v", s.Children)
		}
		if s.Garrison {
			line("Garrison: ON")
		}
		if s.ActiveVerb != "" {
			line("In progress: %s (%d days remaining)", s.ActiveVerb, s.RemainingDays)
		}
		for _, entry := range s.Entries {
			if entry.Place != nil {
				entry.Place.render(line)
			} else if entry.Text == "" {
				line("")
			} else {
				line("%s", entry.Text)
			}
		}
	}
	return b.String()
}

func (p PlaceSighting) render(line func(string, ...any)) {
	line("")
	line("Sees %s [%d]:", p.Name, p.PlaceID)
	line("    Place, %s [%d], population %d", p.Terrain, int(p.Terrain), p.Population)
	if p.Walls > 0 {
		line("    Walls: %d", p.Walls)
	}
	if p.Damage > 0 {
		line("    Economic damage: %d%%", p.Damage)
	}
	if p.Lord != 0 {
		line("    wearing the colors of %d", p.Lord)
	}
	for _, x := range p.Exits {
		line("    direction %d, %s, is %s", int(x.Direction), cmp.Or(x.Name, x.Direction.String()), x.Terrain)
		if x.TravelDays == nil {
			line("        goes to %s [%d]", x.DestName, x.DestID)
		} else {
			line("        goes to %s [%d], %d days", x.DestName, x.DestID, *x.TravelDays)
		}
	}
	for _, m := range p.Market {
		prefix := ""
		if m.StartDay > 0 || m.EndDay > 0 {
			prefix = fmt.Sprintf("between %d and %d ", m.StartDay, m.EndDay)
		}
		line("      %s%s %s [%d] at %d silver", prefix, m.Side, m.Name, m.CommodityID, m.Price)
	}
	for _, o := range p.Occupants {
		detail := string(o.Kind)
		if o.Kind == model.KindUnit {
			detail = fmt.Sprintf("%d %s, armor %d", o.Count, o.Species, o.Armor)
		}
		if o.ColorsVisible && o.Lord != nil {
			detail += fmt.Sprintf(", wearing the colors of %d", *o.Lord)
		}
		if o.StackParent != 0 {
			detail += fmt.Sprintf(", stacked under %d", o.StackParent)
		}
		line("    Sees %s [%d] (%s)", o.Name, o.EntityID, detail)
	}
}
