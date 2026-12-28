package engine

import (
	"fmt"
	"strings"

	"app/tnyc/model"
)

// Report contains only the facts visible to one player, in control-subtree order.
type Report struct {
	PlayerID         model.EntityID
	Turn, Year, Lune int
	Sections         []Section
}

type Section struct {
	EntityID                     model.EntityID
	Name                         string
	Kind                         model.EntityKind
	Location                     model.EntityID
	LocationName                 string
	Count, Armor, Silver, Morale int
	Species                      model.SpeciesID
	Attitude                     model.Attitude
	Lord, StackParent            model.EntityID
	Loyalty                      int
	IsPlayer, Garrison           bool
	ActiveVerb                   string
	RemainingDays                int
	Children                     []model.EntityID
	Entries                      []Entry
}

// An entry is either an event line or an observation at that point in the run.
type Entry struct {
	Seq   int
	Day   int
	Text  string
	Place *PlaceSighting
}

type PlaceSighting struct {
	PlaceID                   model.EntityID
	Name                      string
	Terrain                   model.TerrainID
	Population, Walls, Damage int
	Lord                      model.EntityID
	Exits                     []ExitSighting
	Market                    []model.MarketEntry
	Occupants                 []OccupantSighting
}

type ExitSighting struct {
	Direction  model.DirectionID
	Name       string
	Terrain    model.TerrainID
	DestID     model.EntityID
	DestName   string
	TravelDays *int
}

type OccupantSighting struct {
	EntityID      model.EntityID
	Name          string
	Kind          model.EntityKind
	Count, Armor  int
	Species       model.SpeciesID
	ColorsVisible bool
	Lord          *model.EntityID
	StackParent   model.EntityID
}

type ReportBook struct {
	day         int
	seq         int
	entries     map[model.EntityID][]Entry
	engineLines []string
}

func NewReportBook() *ReportBook {
	return &ReportBook{entries: make(map[model.EntityID][]Entry)}
}

func (rb *ReportBook) LogEntity(id model.EntityID, format string, args ...any) {
	if id != 0 {
		rb.record(id, Entry{Text: fmt.Sprintf(format, args...)})
	}
}

// Sequence spans observers so two visits on the same day have a definite order.
func (rb *ReportBook) record(id model.EntityID, entry Entry) {
	entry.Seq, entry.Day = rb.seq, rb.day
	rb.seq++
	rb.entries[id] = append(rb.entries[id], entry)
}

func (rb *ReportBook) LogEngine(format string, args ...any) {
	rb.engineLines = append(rb.engineLines, fmt.Sprintf(format, args...))
}

func (rb *ReportBook) EngineLog() string {
	if len(rb.engineLines) == 0 {
		return ""
	}
	return strings.Join(rb.engineLines, "\n") + "\n"
}

func (rb *ReportBook) buildReports(state *model.State) map[model.EntityID]Report {
	reports := make(map[model.EntityID]Report)
	for _, player := range state.Players() {
		report := Report{PlayerID: player, Turn: state.Meta.Turn + 1, Year: state.Meta.Year, Lune: state.Meta.Lune}
		for _, id := range state.ControlSubtree(player) {
			e := state.Entities[id]
			s := Section{EntityID: id, Name: e.Name, Kind: e.Kind, Location: e.Location, Attitude: e.DefaultAttitude,
				Lord: e.Lord, Loyalty: e.Loyalty, IsPlayer: e.IsPlayer(), StackParent: e.StackParent, Garrison: e.Garrison,
				Children: state.StackChildren(id), Entries: rb.entries[id]}
			if loc := state.Entities[e.Location]; loc != nil {
				s.LocationName = loc.Name
			}
			if u := e.Unit; u != nil {
				s.Count, s.Species, s.Armor, s.Silver, s.Morale = u.Count, u.Species, u.Armor, u.Silver, u.Morale
			}
			if a := e.ActiveOrder; a != nil {
				s.ActiveVerb, s.RemainingDays = a.Order.DisplayVerb(), a.RemainingDays
			}
			report.Sections = append(report.Sections, s)
		}
		reports[player] = report
	}
	return reports
}
