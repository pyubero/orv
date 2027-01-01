package main

import (
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
)

// Sizes in the graph, in pixels.
const (
	issueWidth, questionWidth  = 220, 180
	cardHeight, detailHeight   = 84, 20
	laneHeight                 = 6 // for an arrow that passes a column
	columnGap, rowGap          = 48, 16
	bandPadding, headingHeight = 16, 44
	unlinkedColumns            = 4
)

// columnX is where a column starts.
func columnX(column int) int { return bandPadding + column*(issueWidth+columnGap) }

// graphParts are what the page can leave out.
var graphParts = []struct{ Name, Label string }{
	{"closed", "Closed issues"},
	{"settled", "Settled questions"},
	{"unlinked", "Issues without links"},
	{"done", "Grey arrows"},
	{"milestones", "Milestones"},
}

type graph struct {
	Bands         []*band
	Arrows        []*arrow
	Width, Height int
}

// band holds the cards of one milestone, or of none.
type band struct {
	Milestone *milestoneView
	Cards     []*card
	Y, Height int
}

type card struct {
	Name, Href, Title, Style string
	Details                  []string
	Badges                   []badge
	X, Y, Width, Height      int
}

type arrow struct {
	Kind   string // waits, part or about
	Blocks bool   // still holds up what it points to
	Path   string
	stops  []*spot // from one card to the other, with a free lane in each column between
}

func (a *arrow) from() *spot { return a.stops[0] }
func (a *arrow) to() *spot   { return a.stops[len(a.stops)-1] }

// spot is a place in a column, for a card or for an arrow that passes by.
type spot struct {
	*card        // nil for an arrow
	band, column int
	height       float64
	middle       float64 // from the top of the band
	near         []*spot // what it's linked to in the columns beside it, in the same band
}

// graph places every issue and question. Those that hold something up are to
// the left of it, which always works out because loops are refused.
func (st *State) graph(shows func(part string) bool) graph {
	bands, bandOf := st.graphBands(shows("milestones"))
	var spots []*spot
	add := func(milestone string, c card) *spot {
		s := &spot{card: &c, band: bandOf[milestone], height: float64(c.Height)}
		spots = append(spots, s)
		return s
	}
	questions, issues := map[QID]*spot{}, map[ID]*spot{}
	for _, q := range st.Questions {
		if q.Open() || q.ToReview() || shows("settled") {
			questions[q.ID] = add(st.milestoneOf(q), questionCard(q))
		}
	}
	for _, is := range st.Issues {
		if is.Status != statusClosed || shows("closed") {
			issues[is.ID] = add(is.Milestone, issueCard(st.row(is)))
		}
	}

	into := map[*spot][]*arrow{}
	link := func(from, to *spot, kind string, blocks bool) {
		if from != nil && to != nil && (blocks || shows("done")) {
			into[to] = append(into[to], &arrow{Kind: kind, Blocks: blocks, stops: []*spot{from, to}})
		}
	}
	for _, is := range st.Issues {
		open := is.Status != statusClosed
		for _, id := range is.After {
			link(issues[id], issues[is.ID], "waits", open && st.Issues[id-1].Status != statusClosed)
		}
		if is.Parent != 0 && !slices.Contains(st.Issues[is.Parent-1].After, is.ID) {
			link(issues[is.ID], issues[is.Parent], "part", open)
		}
	}
	for _, q := range st.Questions {
		if q.Issue == 0 {
			continue
		}
		kind := "about"
		if q.Blocking {
			kind = "waits"
		}
		link(questions[q.ID], issues[q.Issue], kind, q.Blocking && q.Open() && st.Issues[q.Issue-1].Status != statusClosed)
	}

	var arrows []*arrow
	linked := map[*spot]bool{}
	for _, s := range spots {
		for _, a := range withoutImplied(into, s) {
			arrows = append(arrows, a)
			linked[a.from()], linked[s] = true, true
		}
	}
	setColumns(spots, into)

	columns := make([][][]*spot, len(bands)) // by band and column
	unlinked := make([][]*spot, len(bands))
	used := 2 // so there's room for a milestone's name
	place := func(s *spot) {
		for len(columns[s.band]) <= s.column {
			columns[s.band] = append(columns[s.band], nil)
		}
		column := &columns[s.band][s.column]
		s.middle = float64(len(*column) * (cardHeight + rowGap))
		*column = append(*column, s)
		used = max(used, s.column+1)
	}
	for _, s := range spots {
		if linked[s] {
			place(s)
		} else if questions := s.Width == questionWidth; questions || shows("unlinked") {
			unlinked[s.band] = append(unlinked[s.band], s)
			used = max(used, min(unlinkedColumns, len(unlinked[s.band])))
		}
	}
	for _, a := range arrows {
		from, to := a.from(), a.to()
		a.stops = []*spot{from}
		for column := from.column + 1; column < to.column; column++ {
			lane := &spot{band: to.band, column: column, height: laneHeight}
			place(lane)
			a.stops = append(a.stops, lane)
		}
		a.stops = append(a.stops, to)
		for i, s := range a.stops[1:] {
			if before := a.stops[i]; before.band == s.band {
				before.near, s.near = append(before.near, s), append(s.near, before)
			}
		}
	}

	g := graph{Arrows: arrows, Width: columnX(used) - columnGap + bandPadding}
	for i, b := range bands {
		if b.Milestone == nil && len(bands) > 1 && len(columns[i]) == 0 && len(unlinked[i]) == 0 {
			continue // every issue has a milestone
		}
		b.Y = g.Height
		top := b.Y + bandPadding
		if len(bands) > 1 {
			top += headingHeight
		}
		bottom := straighten(columns[i], top)
		for _, column := range columns[i] {
			for _, s := range column {
				if s.card != nil {
					s.Y = int(math.Round(s.middle - s.height/2))
					s.X = columnX(s.column) + issueWidth - s.Width // beside what a question holds up
					b.Cards = append(b.Cards, s.card)
				}
			}
		}
		// What is closed matters least.
		slices.SortStableFunc(unlinked[i], func(a, b *spot) int { return closedLast(a.card) - closedLast(b.card) })
		for row := range slices.Chunk(unlinked[i], unlinkedColumns) {
			height := 0
			for column, s := range row {
				s.X, s.Y = columnX(column), bottom
				height = max(height, s.Height)
				b.Cards = append(b.Cards, s.card)
			}
			bottom += height + rowGap
		}
		b.Height = max(bottom-rowGap, top-bandPadding) + bandPadding - b.Y
		g.Bands = append(g.Bands, b)
		g.Height = b.Y + b.Height + rowGap
	}
	for _, a := range arrows {
		a.draw()
	}
	slices.SortStableFunc(g.Arrows, func(a, b *arrow) int { // so that blocks end up on top
		if a.Blocks == b.Blocks {
			return 0
		} else if b.Blocks {
			return -1
		}
		return 1
	})
	return g
}

// graphBands has the open milestones first, then no milestone, and then the closed ones.
func (st *State) graphBands(milestones bool) (bands []*band, of map[string]int) {
	if !milestones || len(st.Milestones) == 0 {
		return []*band{{}}, nil // everything is in the first one
	}
	of = map[string]int{}
	add := func(closed bool) {
		for _, m := range st.milestoneViews() {
			if m.Closed == closed {
				of[m.Name] = len(bands)
				bands = append(bands, &band{Milestone: &m})
			}
		}
	}
	add(false)
	of[""] = len(bands)
	bands = append(bands, &band{})
	add(true)
	return bands, of
}

func (st *State) milestoneOf(q *Question) string {
	if q.Issue == 0 {
		return ""
	}
	return st.Issues[q.Issue-1].Milestone
}

func issueCard(r row) card {
	c := card{
		Name: r.ID.String(), Href: "/issues/" + r.ID.String(), Title: r.Title,
		Badges: r.Badges, Style: r.Badges[len(r.Badges)-1].Style, // blocked comes after in progress
		Width: issueWidth,
	}
	if r.Detail != "" {
		c.Details = strings.Split(r.Detail, " · ")
	}
	c.Height = cardHeight + len(c.Details)*detailHeight
	return c
}

func questionCard(q *Question) card {
	c := card{
		Name: q.ID.String(), Href: "/questions/" + q.ID.String(), Title: q.Text, Style: "closed",
		Width: questionWidth, Height: cardHeight,
	}
	switch {
	case q.ToReview():
		c.Style, c.Badges = "ready", []badge{{"ready", "To review"}}
	case q.Answer != nil:
		c.Badges = []badge{{"closed", "Answered"}}
	case q.Withdrawn != nil:
		c.Badges = []badge{{"closed", "Withdrawn"}}
	default:
		c.Style, c.Badges = "asking", []badge{{"recommended", "Needs you"}}
	}
	return c
}

func closedLast(c *card) int {
	if c.Style == "closed" {
		return 1
	}
	return 0
}

// withoutImplied leaves out arrows for finished waits that a longer chain of
// arrows already implies. A block is always drawn.
func withoutImplied(into map[*spot][]*arrow, to *spot) []*arrow {
	implied := map[*spot]bool{}
	var walk func(*spot)
	walk = func(s *spot) {
		for _, a := range into[s] {
			if !implied[a.from()] {
				implied[a.from()] = true
				walk(a.from())
			}
		}
	}
	for _, a := range into[to] {
		walk(a.from())
	}
	var kept []*arrow
	for _, a := range into[to] {
		if a.Blocks || a.Kind != "waits" || !implied[a.from()] {
			kept = append(kept, a)
		}
	}
	return kept
}

// setColumns puts each issue right after the last thing it waits for, and each
// question right before its issue.
func setColumns(spots []*spot, into map[*spot][]*arrow) {
	done := map[*spot]bool{}
	var column func(*spot) int
	column = func(s *spot) int {
		if !done[s] {
			done[s] = true
			for _, a := range into[s] {
				s.column = max(s.column, column(a.from())+1)
			}
		}
		return s.column
	}
	for _, s := range spots {
		column(s)
	}
	for _, s := range spots {
		for _, a := range into[s] {
			if a.from().Width == questionWidth {
				a.from().column = s.column - 1
			}
		}
	}
}

// straighten moves the spots of a band up and down until linked ones are about
// level, and returns where the next thing below them can start.
func straighten(columns [][]*spot, top int) int {
	for i := range 20 {
		for n := range columns {
			if i%2 == 1 {
				n = len(columns) - 1 - n
			}
			settle(columns[n])
		}
	}
	first, last := math.Inf(1), math.Inf(-1)
	for _, column := range columns {
		for _, s := range column {
			first, last = min(first, s.middle-s.height/2), max(last, s.middle+s.height/2)
		}
	}
	if first > last {
		return top // there are none
	}
	for _, column := range columns {
		for _, s := range column {
			s.middle += float64(top) - first
		}
	}
	return top + int(math.Ceil(last-first)) + rowGap
}

// settle brings each spot of a column as close as it can to the middle of what
// it's linked to, without two of them touching.
func settle(column []*spot) {
	for _, s := range column {
		if len(s.near) > 0 {
			sum := 0.0
			for _, other := range s.near {
				sum += other.middle
			}
			s.middle = sum / float64(len(s.near))
		}
	}
	slices.SortStableFunc(column, func(a, b *spot) int {
		if a.middle < b.middle {
			return -1
		} else if a.middle > b.middle {
			return 1
		}
		return 0
	})
	// Spots that would touch become one pile, which goes where its spots want
	// to be on average. That can make it touch the pile above, and so on.
	type pile struct {
		spots  []*spot
		sum    float64 // of where its top would be for each spot to be in its place
		height float64
	}
	top := func(p pile) float64 { return p.sum / float64(len(p.spots)) }
	var piles []pile
	for _, s := range column {
		p := pile{[]*spot{s}, s.middle - s.height/2, s.height + rowGap}
		for len(piles) > 0 {
			above := piles[len(piles)-1]
			if top(above)+above.height <= top(p) {
				break
			}
			p = pile{
				append(above.spots, p.spots...),
				above.sum + p.sum - above.height*float64(len(p.spots)),
				above.height + p.height,
			}
			piles = piles[:len(piles)-1]
		}
		piles = append(piles, p)
	}
	for _, p := range piles {
		y := top(p)
		for _, s := range p.spots {
			s.middle = y + s.height/2
			y += s.height + rowGap
		}
	}
}

// draw runs the line between the columns' cards, so it never crosses one.
func (a *arrow) draw() {
	const head = 9 // the arrowhead starts where the line ends
	from := a.from()
	x, y := columnX(from.column)+issueWidth, from.middle
	a.Path = fmt.Sprintf("M%d %.1f", x, y)
	for i, s := range a.stops[1:] {
		end := columnX(s.column)
		last := i == len(a.stops)-2
		if last {
			end -= head
		}
		bend := (x + end) / 2
		a.Path += fmt.Sprintf(" C%d %.1f %d %.1f %d %.1f", bend, y, bend, s.middle, end, s.middle)
		if !last {
			end += issueWidth
			a.Path += fmt.Sprintf(" H%d", end)
		}
		x, y = end, s.middle
	}
}

func graphPage(st *State, r *http.Request) (page, error) {
	// The form also sends an empty one, to tell "nothing ticked" from "just opened".
	ticked, chosen := r.URL.Query()["show"]
	shows := func(part string) bool { return !chosen || slices.Contains(ticked, part) }
	return page{Title: "Graph", Section: "graph", Data: struct {
		graph
		Parts any
		Shows func(string) bool
	}{st.graph(shows), graphParts, shows}}, nil
}
