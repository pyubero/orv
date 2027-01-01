package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// randomState makes a project in which an issue only waits for earlier ones.
func randomState(t *testing.T, seed uint64) *State {
	t.Helper()
	random := rand.New(rand.NewPCG(seed, 0))
	st := &State{Milestones: []*Milestone{{Name: "a"}, {Name: "b"}, {Name: "empty"}}}
	size := 1 + random.IntN(25)
	for id := ID(1); int(id) <= size; id++ {
		is := &Issue{ID: id, Status: statusOpen, Milestone: []string{"", "a", "b"}[random.IntN(3)]}
		for range random.IntN(4) {
			if id > 1 {
				is.After = *merge(is.After, []ID{1 + ID(random.IntN(int(id)-1))}, nil)
			}
		}
		if int(id) < size && random.IntN(4) == 0 {
			is.Parent = id + 1 + ID(random.IntN(size-int(id)))
		}
		st.Issues = append(st.Issues, is)
		switch {
		case len(st.openChildren(id)) == 0 && random.IntN(2) == 0:
			is.Status = statusClosed
		case random.IntN(3) == 0:
			is.Status, is.Owner = statusInProgress, "x"
		}
	}
	for id := QID(1); int(id) <= random.IntN(10); id++ {
		q := &Question{ID: id, Issue: ID(random.IntN(size + 1)), Blocking: random.IntN(2) == 0}
		switch random.IntN(4) {
		case 0:
			q.Answer = &Answer{}
		case 1:
			q.Withdrawn = &Withdrawal{}
		}
		st.Questions = append(st.Questions, q)
	}
	for _, m := range st.Milestones {
		m.Closed = !slices.ContainsFunc(st.Issues, func(is *Issue) bool { return is.Milestone == m.Name && is.Status != statusClosed })
	}
	if err := st.check(); err != nil {
		t.Fatal(err)
	}
	return st
}

func everything(string) bool { return true }

func (g graph) names() []string {
	var names []string
	for _, b := range g.Bands {
		for _, c := range b.Cards {
			names = append(names, c.Name)
		}
	}
	slices.Sort(names)
	return names
}

func TestGraphLayout(t *testing.T) {
	for seed := range uint64(300) {
		st := randomState(t, seed)
		parts := map[string]bool{}
		for i, part := range graphParts {
			parts[part.Name] = seed%2 == 0 || seed>>(i+1)&1 == 0 // often everything
		}
		g := st.graph(func(part string) bool { return parts[part] })

		var items, blocks, drawn []string
		for _, is := range st.Issues {
			items = append(items, is.ID.String())
			if is.Status != statusClosed {
				for _, name := range st.blockedBy(is) {
					blocks = append(blocks, name+" "+is.ID.String())
				}
			}
		}
		for _, q := range st.Questions {
			items = append(items, q.ID.String())
		}
		slices.Sort(items)
		if names := g.names(); seed%2 == 0 && !slices.Equal(names, items) {
			t.Errorf("seed %d shows %v, want %v", seed, names, items)
		}

		for _, a := range g.Arrows {
			from, to := a.from(), a.to()
			if from.X+from.Width >= to.X {
				t.Errorf("seed %d: %s isn't to the left of %s", seed, from.Name, to.Name)
			}
			if a.Blocks {
				drawn = append(drawn, from.Name+" "+to.Name)
			}
			for _, lane := range a.stops[1 : len(a.stops)-1] {
				for _, b := range g.Bands {
					for _, c := range b.Cards {
						if y := int(lane.middle); columnX(lane.column) < c.X+c.Width && c.X < columnX(lane.column)+issueWidth && c.Y <= y && y <= c.Y+c.Height {
							t.Errorf("seed %d: the arrow from %s to %s crosses %s", seed, from.Name, to.Name, c.Name)
						}
					}
				}
			}
		}
		slices.Sort(blocks)
		slices.Sort(drawn)
		if !slices.Equal(drawn, blocks) {
			t.Errorf("seed %d draws the blocks %v, want %v", seed, drawn, blocks)
		}

		var cards []*card
		for i, b := range g.Bands {
			if i > 0 && b.Y < g.Bands[i-1].Y+g.Bands[i-1].Height || b.Y+b.Height > g.Height {
				t.Errorf("seed %d: band %d is out of place", seed, i)
			}
			for _, c := range b.Cards {
				if c.X < 0 || c.X+c.Width > g.Width || c.Y < b.Y || c.Y+c.Height > b.Y+b.Height {
					t.Errorf("seed %d: %s is outside its band", seed, c.Name)
				}
				for _, other := range cards {
					if c.X < other.X+other.Width && other.X < c.X+c.Width && c.Y < other.Y+other.Height && other.Y < c.Y+c.Height {
						t.Errorf("seed %d: %s covers %s", seed, c.Name, other.Name)
					}
				}
				cards = append(cards, c)
			}
		}
	}
}

func TestGraphLeavesOutImpliedArrows(t *testing.T) {
	draws := func(st *State) string {
		var out []string
		for _, a := range st.graph(everything).Arrows {
			out = append(out, fmt.Sprintf("%s>%s %s %v", a.from().Name, a.to().Name, a.Kind, a.Blocks))
		}
		slices.Sort(out)
		return strings.Join(out, ", ")
	}
	st := &State{Issues: []*Issue{
		{ID: 1, Status: statusClosed},
		{ID: 2, Status: statusClosed, After: []ID{1}},
		{ID: 3, Status: statusOpen, After: []ID{1, 2}},
	}}
	if got := draws(st); got != "orv-1>orv-2 waits false, orv-2>orv-3 waits false" {
		t.Errorf("with everything finished: %s", got)
	}
	st.Issues[0].Status = statusOpen
	if got := draws(st); got != "orv-1>orv-2 waits false, orv-1>orv-3 waits true, orv-2>orv-3 waits false" {
		t.Errorf("a block must always show: %s", got)
	}
}

func TestGraphTickBoxes(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Finished", "--milestone", "v0.1")
	p.ok("o", "new", "Next", "--after", "1", "--milestone", "v0.1")
	p.ok("o", "new", "Last", "--after", "2")
	p.ok("o", "new", "Alone")
	p.ok("o", "ask", "Settled?", "--issue", "2", "--blocking")
	p.ok("o", "ask", "Unsettled?", "--issue", "2", "--blocking")
	p.ok("o", "ask", "General?")
	p.ok(ownerName(), "answer", "q-1", "Yes")
	p.ok("o", "close", "1")
	address := p.serve()
	all := map[string]string{
		"Finished": `title="Finished"`, "Next": `title="Next · blocked by q-2"`, "Last": `title="Last · blocked by orv-2"`,
		"Alone": `title="Alone"`, "Settled?": `title="Settled?"`, "Unsettled?": `title="Unsettled?"`, "General?": `title="General?"`,
		"grey": `class="arrow waits" marker-end="url(#head)" d=`, "red": `class="arrow waits blocks" marker-end="url(#block)" d=`,
		"milestone": `class="milestone"`,
	}
	for hidden, gone := range map[string][]string{
		"":           nil,
		"closed":     {"Finished"},
		"settled":    {"Settled?"},
		"unlinked":   {"Alone"},
		"done":       {"grey"},
		"milestones": {"milestone"},
	} {
		query := "?show="
		for _, part := range graphParts {
			if part.Name != hidden {
				query += "&show=" + part.Name
			}
		}
		if hidden == "" {
			query = ""
		}
		_, _, body := fetch(t, "GET", address+"/graph"+query, "")
		for name, text := range all {
			if strings.Contains(body, text) == slices.Contains(gone, name) {
				t.Errorf("without %q, %s is wrong:\n%s", hidden, name, body)
			}
		}
		for _, part := range graphParts {
			if strings.Contains(body, `value="`+part.Name+`" checked`) != (part.Name != hidden) {
				t.Errorf("without %q, the box for %s is wrong", hidden, part.Name)
			}
		}
	}
	if _, _, body := fetch(t, "GET", address+"/graph?show=", ""); strings.Contains(body, " checked") || !strings.Contains(body, all["Next"]) || !strings.Contains(body, all["General?"]) {
		t.Errorf("with nothing ticked, open work or questions are missing:\n%s", body)
	}
}
