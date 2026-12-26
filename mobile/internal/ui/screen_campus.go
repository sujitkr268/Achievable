package ui

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"campushive/mobile/internal/api"
	"campushive/mobile/internal/data"
	"campushive/mobile/internal/store"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type CampusSub int

const (
	CampusPyqs CampusSub = iota
	CampusMar
	CampusCgpa
	CampusPortals
)

type CampusScreen struct {
	app  *App
	list widget.List

	mu         sync.Mutex
	userRecord *api.UserRecord
	papers     []api.PyqPaper
	syncMsg    string
	loading    bool

	// Check-in form
	rollEd       widget.Editor
	verifyBranch string
	branchBtns   []widget.Clickable
	verifyBtn    widget.Clickable
	verifyErr    string

	// Sub-tabs
	sub        CampusSub
	subBtns    [4]widget.Clickable
	pyqBranch  string
	pyqSem     int
	pyqSearch  widget.Editor
	pyqBrBtns  []widget.Clickable
	pyqSemBtns [9]widget.Clickable
	syncBtn    widget.Clickable
	addToggle  widget.Clickable
	showAdd    bool

	addCodeEd widget.Editor
	addSubjEd widget.Editor
	addURLEd  widget.Editor
	addSemEd  widget.Editor
	addYearEd widget.Editor
	addSubmit widget.Clickable

	portalBtn widget.Clickable
	paperBtns []widget.Clickable
	marBtns   []widget.Clickable
	linkBtns  []widget.Clickable

	// CGPA calculator
	cgpaRows    []store.CgpaRow
	cgpaNameEds []*widget.Editor
	cgpaCredEds []*widget.Editor
	cgpaGrdBtns []widget.Clickable
	cgpaDelBtns []widget.Clickable
	cgpaAddBtn  widget.Clickable
}

var gradeOrder = []string{"O", "E", "A", "B", "C", "D", "F"}
var gradePoints = map[string]float64{"O": 10, "E": 9, "A": 8, "B": 7, "C": 6, "D": 5, "F": 2}

func NewCampusScreen(a *App) *CampusScreen {
	c := &CampusScreen{
		app:          a,
		list:         widget.List{List: layout.List{Axis: layout.Vertical}},
		rollEd:       widget.Editor{SingleLine: true},
		verifyBranch: "CSE",
		branchBtns:   make([]widget.Clickable, len(data.HitBranches)),
		papers:       a.store.Get().CachedPyqs,
		pyqBranch:    "All",
		pyqSearch:    widget.Editor{SingleLine: true},
		pyqBrBtns:    make([]widget.Clickable, len(data.HitBranches)+1),
		addCodeEd:    widget.Editor{SingleLine: true},
		addSubjEd:    widget.Editor{SingleLine: true},
		addURLEd:     widget.Editor{SingleLine: true},
		addSemEd:     widget.Editor{SingleLine: true},
		addYearEd:    widget.Editor{SingleLine: true},
		marBtns:      make([]widget.Clickable, len(data.MarActivities)),
		linkBtns:     make([]widget.Clickable, len(data.HitPortals)),
	}
	c.addSemEd.SetText("3")
	c.addYearEd.SetText("2025")
	c.initCgpa(a.store.Get().CgpaRows)
	return c
}

func (c *CampusScreen) initCgpa(rows []store.CgpaRow) {
	c.cgpaRows = append([]store.CgpaRow(nil), rows...)
	c.cgpaNameEds = make([]*widget.Editor, len(rows))
	c.cgpaCredEds = make([]*widget.Editor, len(rows))
	c.cgpaGrdBtns = make([]widget.Clickable, len(rows))
	c.cgpaDelBtns = make([]widget.Clickable, len(rows))
	for i, r := range rows {
		ne := &widget.Editor{SingleLine: true}
		ne.SetText(r.Name)
		ce := &widget.Editor{SingleLine: true}
		ce.SetText(fmt.Sprintf("%g", r.Credits))
		c.cgpaNameEds[i] = ne
		c.cgpaCredEds[i] = ce
	}
}

func (c *CampusScreen) persistCgpa() {
	for i := range c.cgpaRows {
		c.cgpaRows[i].Name = c.cgpaNameEds[i].Text()
		if v, err := strconv.ParseFloat(strings.TrimSpace(c.cgpaCredEds[i].Text()), 64); err == nil && v >= 0 {
			c.cgpaRows[i].Credits = v
		}
	}
	c.app.store.SetCgpaRows(c.cgpaRows)
}

func (c *CampusScreen) LoadAll() {
	go func() {
		rec, err := c.app.client.GetCurrentUserRecord()
		if err == nil && rec != nil {
			c.mu.Lock()
			c.userRecord = rec
			if rec.Branch != nil && *rec.Branch != "" {
				c.verifyBranch = *rec.Branch
			}
			c.mu.Unlock()
		}
		res, err := c.app.client.ListPyqs()
		if err == nil && res != nil {
			c.mu.Lock()
			c.papers = res.Papers
			c.mu.Unlock()
			c.app.store.SetCachedPyqs(res.Papers)
		}
		c.app.Invalidate()
	}()
}

func (c *CampusScreen) submitVerify() {
	roll := strings.TrimSpace(c.rollEd.Text())
	if roll == "" {
		c.mu.Lock()
		c.verifyErr = "Please enter your university roll number."
		c.mu.Unlock()
		return
	}
	c.mu.Lock()
	c.verifyErr = ""
	c.loading = true
	br := c.verifyBranch
	c.mu.Unlock()

	go func() {
		rec, err := c.app.client.VerifyStudent(api.VerifyRequest{
			University:  "MAKAUT",
			College:     "Haldia Institute of Technology",
			ProgramType: "B.Tech",
			Branch:      br,
			RollNumber:  roll,
		})
		c.mu.Lock()
		c.loading = false
		if err != nil {
			c.verifyErr = err.Error()
		} else {
			c.userRecord = rec
			c.app.ShowSuccessSheet("Campus Hub Unlocked!", "Your HIT roll number is now verified.", "Continue")
		}
		c.mu.Unlock()
		c.app.Invalidate()
	}()
}

func (c *CampusScreen) syncPyqs() {
	c.mu.Lock()
	c.syncMsg = "Syncing hitcse.in..."
	c.mu.Unlock()
	go func() {
		res, err := c.app.client.SyncPyqs()
		c.mu.Lock()
		if err != nil {
			c.syncMsg = "Sync failed: " + err.Error()
		} else {
			c.papers = res.Papers
			c.syncMsg = fmt.Sprintf("Synced (%d papers, +%d new)", res.Count, res.Added)
			c.app.store.SetCachedPyqs(res.Papers)
		}
		c.mu.Unlock()
		c.app.Invalidate()
	}()
}

func (c *CampusScreen) addPyq() {
	sem, _ := strconv.Atoi(strings.TrimSpace(c.addSemEd.Text()))
	if sem < 1 || sem > 8 {
		sem = 3
	}
	br := c.pyqBranch
	if br == "All" {
		br = "CSE"
	}
	req := api.CreatePyqRequest{
		Code:     strings.TrimSpace(c.addCodeEd.Text()),
		Subject:  strings.TrimSpace(c.addSubjEd.Text()),
		URL:      strings.TrimSpace(c.addURLEd.Text()),
		Branch:   br,
		Semester: sem,
		Years:    strings.TrimSpace(c.addYearEd.Text()),
	}
	go func() {
		p, err := c.app.client.CreatePyq(req)
		if err != nil {
			c.app.Toast(err.Error())
			return
		}
		c.mu.Lock()
		c.papers = append([]api.PyqPaper{*p}, c.papers...)
		c.showAdd = false
		c.mu.Unlock()
		c.addCodeEd.SetText("")
		c.addSubjEd.SetText("")
		c.addURLEd.SetText("")
		c.app.ShowSuccessSheet("PYQ Added!", "Thanks for contributing to the HIT archive.", "Done")
		c.app.Invalidate()
	}()
}

func (c *CampusScreen) Layout(gtx layout.Context) layout.Dimensions {
	u := c.app.User()
	c.mu.Lock()
	rec := c.userRecord
	c.mu.Unlock()

	verified := (u != nil && (u.IsOwner || u.VerificationStatus == "verified")) ||
		(rec != nil && rec.VerificationStatus == "verified")

	if !verified {
		return c.layoutGate(gtx)
	}

	for i := range c.subBtns {
		if c.subBtns[i].Clicked(gtx) {
			c.sub = CampusSub(i)
		}
	}

	th := c.app.th
	return th.List(gtx, &c.list, 2, func(gtx layout.Context, idx int) layout.Dimensions {
		if idx == 0 {
			return layout.Inset{Top: 14, Bottom: 8, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				subNames := [4]string{"PYQs", "MAR 100", "SGPA Calc", "Portals"}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.H1(gtx, "HIT Campus Hub")
					}),
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Muted(gtx, "Haldia Institute of Technology · MAKAUT")
					}),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.FlowWrap(gtx, 6, 6, 4, func(gtx layout.Context, i int) layout.Dimensions {
							return th.Chip(gtx, &c.subBtns[i], subNames[i], c.sub == CampusSub(i))
						})
					}),
				)
			})
		}

		return layout.Inset{Top: 4, Bottom: 20, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			switch c.sub {
			case CampusPyqs:
				return c.layoutPyqs(gtx)
			case CampusMar:
				return c.layoutMar(gtx)
			case CampusCgpa:
				return c.layoutCgpa(gtx)
			default:
				return c.layoutPortals(gtx)
			}
		})
	})
}

func isValidHitRoll(roll string) bool {
	if len(roll) != 11 || !strings.HasPrefix(roll, "103") {
		return false
	}
	for i := 0; i < len(roll); i++ {
		if roll[i] < '0' || roll[i] > '9' {
			return false
		}
	}
	return true
}

func (c *CampusScreen) layoutGate(gtx layout.Context) layout.Dimensions {
	for i, br := range data.HitBranches {
		if c.branchBtns[i].Clicked(gtx) {
			c.verifyBranch = br
		}
	}
	rollText := strings.TrimSpace(c.rollEd.Text())
	rollValid := isValidHitRoll(rollText)
	if c.verifyBtn.Clicked(gtx) && rollValid {
		c.submitVerify()
	}

	c.mu.Lock()
	errMsg := c.verifyErr
	c.mu.Unlock()

	th := c.app.th
	return th.List(gtx, &c.list, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, 18, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Badge(gtx, "HIT STUDENT CHECK-IN", th.P.BrandSoft, th.P.BrandText)
					}),
					layout.Rigid(layout.Spacer{Height: 10}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.H1(gtx, "Verify Roll Number")
					}),
					layout.Rigid(layout.Spacer{Height: 6}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Muted(gtx, "Enter your 11-digit MAKAUT / HIT roll number (starts with 103...) to unlock PYQs, MAR Tracker, and SGPA Calculator.")
					}),
					layout.Rigid(layout.Spacer{Height: 14}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Caption(gtx, "Select Branch")
					}),
					layout.Rigid(layout.Spacer{Height: 6}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.FlowWrap(gtx, 6, 6, len(data.HitBranches), func(gtx layout.Context, i int) layout.Dimensions {
							return th.Chip(gtx, &c.branchBtns[i], data.HitBranches[i], c.verifyBranch == data.HitBranches[i])
						})
					}),
					layout.Rigid(layout.Spacer{Height: 14}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return th.Caption(gtx, "University Roll Number")
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								l := material.Caption(th.Mat, fmt.Sprintf("%d/11", len(rollText)))
								l.Color = th.P.Faint
								if rollValid {
									l.Color = th.P.Success
								}
								return l.Layout(gtx)
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: 6}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.InputBox(gtx, &c.rollEd, "e.g. 10300123045")
					}),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if rollValid {
							return th.PrimaryBtn(gtx, &c.verifyBtn, "Unlock Campus Hub")
						}
						return th.DisabledBtn(gtx, "Unlock Campus Hub")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if errMsg == "" {
							return layout.Dimensions{}
						}
						return layout.Inset{Top: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							l := material.Body2(th.Mat, errMsg)
							l.Color = th.P.Danger
							return l.Layout(gtx)
						})
					}),
				)
			})
		})
	})
}

func (c *CampusScreen) layoutPyqs(gtx layout.Context) layout.Dimensions {
	if c.pyqBrBtns[0].Clicked(gtx) {
		c.pyqBranch = "All"
	}
	for i, br := range data.HitBranches {
		if c.pyqBrBtns[i+1].Clicked(gtx) {
			c.pyqBranch = br
		}
	}
	for i := range c.pyqSemBtns {
		if c.pyqSemBtns[i].Clicked(gtx) {
			c.pyqSem = i
		}
	}
	if c.syncBtn.Clicked(gtx) {
		c.syncPyqs()
	}
	if c.addToggle.Clicked(gtx) {
		c.showAdd = !c.showAdd
	}
	if c.addSubmit.Clicked(gtx) {
		c.addPyq()
	}

	c.mu.Lock()
	papers := append([]api.PyqPaper(nil), c.papers...)
	syncMsg := c.syncMsg
	c.mu.Unlock()

	q := strings.ToLower(strings.TrimSpace(c.pyqSearch.Text()))
	var filtered []api.PyqPaper
	for _, p := range papers {
		if c.pyqBranch != "All" && p.Branch != c.pyqBranch && p.Branch != "Common" {
			continue
		}
		if c.pyqSem > 0 && p.Semester != c.pyqSem {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Code+" "+p.Subject), q) {
			continue
		}
		filtered = append(filtered, p)
	}
	if len(c.paperBtns) < len(filtered) {
		c.paperBtns = make([]widget.Clickable, len(filtered))
	}
	for i := range filtered {
		if c.paperBtns[i].Clicked(gtx) {
			openExternal(c.app, filtered[i].URL)
		}
	}

	th := c.app.th
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return th.PrimaryBtn(gtx, &c.syncBtn, "Sync HIT PYQs")
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := "+ Add PYQ"
					if c.showAdd {
						lbl = "Close"
					}
					return th.SecondaryBtn(gtx, &c.addToggle, lbl)
				}),
			)
		}),
	}
	if syncMsg != "" {
		children = append(children,
			layout.Rigid(layout.Spacer{Height: 6}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Caption(gtx, syncMsg)
			}),
		)
	}
	if c.showAdd {
		children = append(children,
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &c.addCodeEd, "Paper Code (e.g. PCC-CS501)") }),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &c.addSubjEd, "Subject Name") }),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &c.addURLEd, "PDF / Drive URL (https://...)") }),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &c.addSemEd, "Sem (1-8)") }),
								layout.Rigid(layout.Spacer{Width: 8}.Layout),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &c.addYearEd, "Year (e.g. 2025)") }),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 10}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.PrimaryBtn(gtx, &c.addSubmit, "Save PYQ") }),
					)
				})
			}),
		)
	}

	if hub, ok := data.DepartmentHubs[c.pyqBranch]; ok {
		if c.portalBtn.Clicked(gtx) {
			openExternal(c.app, hub.PortalURL)
		}
		children = append(children,
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.CardBg(gtx, 12, th.P.BrandSoft, th.P.Brand, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, hub.FullName) }),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Caption(gtx, hub.NotesNote) }),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SecondaryBtn(gtx, &c.portalBtn, "Open "+hub.PortalLabel) }),
					)
				})
			}),
		)
	}

	children = append(children,
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &c.pyqSearch, "Search PYQs by code or subject...") }),
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.FlowWrap(gtx, 6, 6, len(data.HitBranches)+1, func(gtx layout.Context, i int) layout.Dimensions {
				if i == 0 {
					return th.Chip(gtx, &c.pyqBrBtns[0], "All", c.pyqBranch == "All")
				}
				br := data.HitBranches[i-1]
				return th.Chip(gtx, &c.pyqBrBtns[i], br, c.pyqBranch == br)
			})
		}),
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.FlowWrap(gtx, 6, 6, 9, func(gtx layout.Context, i int) layout.Dimensions {
				lbl := "All Sem"
				if i > 0 {
					lbl = fmt.Sprintf("Sem %d", i)
				}
				return th.Chip(gtx, &c.pyqSemBtns[i], lbl, c.pyqSem == i)
			})
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
	)

	for i := range filtered {
		idx := i
		p := filtered[idx]
		children = append(children,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return c.paperBtns[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.Badge(gtx, fmt.Sprintf("%s · %s · Sem %d · %s", p.Code, p.Branch, p.Semester, p.Years), th.P.Surface2, th.P.BrandText)
								}),
								layout.Rigid(layout.Spacer{Height: 6}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									l := material.Body1(th.Mat, p.Subject)
									l.Color = th.P.Text
									l.Font.Weight = font.SemiBold
									return l.Layout(gtx)
								}),
								layout.Rigid(layout.Spacer{Height: 4}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.Caption(gtx, "Tap to open PDF / portal ->")
								}),
							)
						})
					})
				})
			}),
		)
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (c *CampusScreen) layoutMar(gtx layout.Context) layout.Dimensions {
	total := 0
	for i, item := range data.MarActivities {
		if c.marBtns[i].Clicked(gtx) {
			c.app.store.ToggleMar(item.ID)
		}
		if c.app.store.IsMarChecked(item.ID) {
			total += item.Points
		}
	}
	pct := float32(total) / 100.0
	if pct > 1 {
		pct = 1
	}

	th := c.app.th
	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.CircularGauge(gtx, pct, 68, th.P.Brand, fmt.Sprintf("%d", total))
					}),
					layout.Rigid(layout.Spacer{Width: 14}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.H2(gtx, fmt.Sprintf("MAR: %d / 100 pts", total))
							}),
							layout.Rigid(layout.Spacer{Height: 4}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.Muted(gtx, "25 pts/year target · 100 total for B.Tech")
							}),
						)
					}),
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
	}

	for i, item := range data.MarActivities {
		idx := i
		act := item
		done := c.app.store.IsMarChecked(act.ID)
		bg, border := th.P.Surface, th.P.Line
		if done {
			bg, border = th.P.SuccessSoft, th.P.Success
		}
		kids = append(kids,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return c.marBtns[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return th.CardBg(gtx, 14, bg, border, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									prefix := "[ ] "
									if done {
										prefix = "[x] "
									}
									l := material.Body1(th.Mat, fmt.Sprintf("%s%s (+%d)", prefix, act.Label, act.Points))
									l.Color = th.P.Text
									l.Font.Weight = font.SemiBold
									return l.Layout(gtx)
								}),
								layout.Rigid(layout.Spacer{Height: 4}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.Caption(gtx, act.Hint)
								}),
							)
						})
					})
				})
			}),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

func (c *CampusScreen) layoutCgpa(gtx layout.Context) layout.Dimensions {
	changed := false
	for i := range c.cgpaRows {
		if c.cgpaGrdBtns[i].Clicked(gtx) {
			cur := c.cgpaRows[i].Grade
			next := gradeOrder[0]
			for gi, g := range gradeOrder {
				if g == cur {
					next = gradeOrder[(gi+1)%len(gradeOrder)]
					break
				}
			}
			c.cgpaRows[i].Grade = next
			changed = true
		}
		if c.cgpaDelBtns[i].Clicked(gtx) && len(c.cgpaRows) > 1 {
			rows := append([]store.CgpaRow(nil), c.cgpaRows[:i]...)
			rows = append(rows, c.cgpaRows[i+1:]...)
			c.initCgpa(rows)
			c.persistCgpa()
			break
		}
	}
	if c.cgpaAddBtn.Clicked(gtx) {
		rows := append(c.cgpaRows, store.CgpaRow{
			Name:    fmt.Sprintf("Subject %d", len(c.cgpaRows)+1),
			Credits: 3,
			Grade:   "E",
		})
		c.initCgpa(rows)
		changed = true
	}
	if changed {
		c.persistCgpa()
	}

	var totCred, weighted float64
	for i, r := range c.cgpaRows {
		cr := r.Credits
		if v, err := strconv.ParseFloat(strings.TrimSpace(c.cgpaCredEds[i].Text()), 64); err == nil && v >= 0 {
			cr = v
		}
		totCred += cr
		weighted += cr * gradePoints[r.Grade]
	}
	sgpa := 0.0
	pct := 0.0
	if totCred > 0 {
		sgpa = weighted / totCred
		if sgpa > 0.75 {
			pct = (sgpa - 0.75) * 10
		}
	}

	th := c.app.th
	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Caption(gtx, "SGPA") }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, fmt.Sprintf("%.2f", sgpa)) }),
						)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Caption(gtx, "MAKAUT %") }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, fmt.Sprintf("%.1f%%", pct)) }),
						)
					}),
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
	}

	for i := range c.cgpaRows {
		idx := i
		kids = append(kids,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return th.Card(gtx, 12, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.InputBox(gtx, c.cgpaNameEds[idx], "Subject")
							}),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return th.InputBox(gtx, c.cgpaCredEds[idx], "Credits")
									}),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										g := c.cgpaRows[idx].Grade
										return th.SecondaryBtn(gtx, &c.cgpaGrdBtns[idx], fmt.Sprintf("%s (%g)", g, gradePoints[g]))
									}),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return th.DangerBtn(gtx, &c.cgpaDelBtns[idx], "Del")
									}),
								)
							}),
						)
					})
				})
			}),
		)
	}

	kids = append(kids,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.PrimaryBtn(gtx, &c.cgpaAddBtn, "+ Add Subject")
		}),
	)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}

func (c *CampusScreen) layoutPortals(gtx layout.Context) layout.Dimensions {
	for i, p := range data.HitPortals {
		if c.linkBtns[i].Clicked(gtx) {
			openExternal(c.app, p.URL)
		}
	}
	th := c.app.th
	var kids []layout.FlexChild
	for i, p := range data.HitPortals {
		idx := i
		portal := p
		kids = append(kids,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return c.linkBtns[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, portal.Title) }),
								layout.Rigid(layout.Spacer{Height: 4}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, portal.Subtitle) }),
							)
						})
					})
				})
			}),
		)
	}
	kids = append(kids, layout.Rigid(layout.Spacer{Height: 8}.Layout))
	for _, tr := range data.PlacementTracks {
		track := tr
		kids = append(kids,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
						bKids := []layout.FlexChild{
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, track.Tag, th.P.BrandSoft, th.P.BrandText) }),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, track.Title) }),
							layout.Rigid(layout.Spacer{Height: 4}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, track.Description) }),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
						}
						for _, b := range track.Bullets {
							bullet := "• " + b
							bKids = append(bKids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.Caption(gtx, bullet)
							}))
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, bKids...)
					})
				})
			}),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
}
