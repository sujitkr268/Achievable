package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"

	"campushive/mobile/internal/api"
	"campushive/mobile/internal/data"
	"campushive/mobile/internal/updater"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type MoreScreen struct {
	app  *App
	list widget.List

	hubBtns    [8]widget.Clickable
	updChkBtn  widget.Clickable
	updInstBtn widget.Clickable
	themeRow   widget.Clickable
	themeSheet bool
	themeClose widget.Clickable
	themeOpts  []widget.Clickable
	logoutRow  widget.Clickable

	// News
	mu          sync.Mutex
	articles    []api.NewsArticle
	newsLoading bool
	newsLive    bool
	newsSrc    string
	newsSearch widget.Editor
	newsSrcBtn [4]widget.Clickable
	newsRefBtn widget.Clickable
	newsBtns   []widget.Clickable

	// Issues (Programs)
	issues     []api.GitHubIssue
	issuesLive bool
	progBtns   []widget.Clickable
	issueBtns  []widget.Clickable

	// Deals
	dealCat      string
	dealFreeOnly bool
	dealCatBtns  []widget.Clickable
	dealFreeBtn  widget.Clickable
	dealBtns     []widget.Clickable

	// Saved & This Week
	savedClearBtn widget.Clickable
	resItemBtns   []widget.Clickable

	// Submit & Feedback
	subTitleEd   widget.Editor
	subURLEd     widget.Editor
	subNoteEd    widget.Editor
	subShelfIdx  int
	subTypeIdx   int
	subPriceIdx  int
	subShelfBtn  widget.Clickable
	subTypeBtn   widget.Clickable
	subPriceBtn  widget.Clickable
	subSendBtn   widget.Clickable

	fbCatIdx  int
	fbCatBtn  widget.Clickable
	fbMsgEd   widget.Editor
	fbSendBtn widget.Clickable

	pickerKind  string // "", "shelf", "type", "price", "fbcat"
	pickerClose widget.Clickable
	pickerList  widget.List
	pickerBtns  []widget.Clickable
}

var (
	newsSources  = []string{"All", "Hacker News", "Dev.to", "Lobste.rs"}
	fbCategories = []string{"Feature request", "Bug report", "Resource suggestion", "Campus Hub"}
)

func NewMoreScreen(a *App) *MoreScreen {
	return &MoreScreen{
		app:         a,
		list:        widget.List{List: layout.List{Axis: layout.Vertical}},
		articles:    a.store.Get().CachedNews,
		newsSrc:     "All",
		newsSearch:  widget.Editor{SingleLine: true},
		dealCat:     "All",
		dealCatBtns: make([]widget.Clickable, len(data.DealCategories)),
		progBtns:    make([]widget.Clickable, len(data.Programs)),
		themeOpts:   make([]widget.Clickable, len(ThemeModes)),
		subTitleEd:  widget.Editor{SingleLine: true},
		subURLEd:    widget.Editor{SingleLine: true},
		subNoteEd:   widget.Editor{SingleLine: false},
		fbMsgEd:     widget.Editor{SingleLine: false},
		pickerList:  widget.List{List: layout.List{Axis: layout.Vertical}},
	}
}

func (m *MoreScreen) LoadNews() {
	m.mu.Lock()
	m.newsLoading = true
	m.mu.Unlock()
	go func() {
		res, err := m.app.client.ListNews()
		m.mu.Lock()
		m.newsLoading = false
		if err != nil {
			m.mu.Unlock()
			m.app.Toast("News load failed: " + err.Error())
			m.app.Invalidate()
			return
		}
		m.articles = res.Articles
		m.newsLive = res.Live
		m.mu.Unlock()
		m.app.store.SetCachedNews(res.Articles)
		m.app.Invalidate()
	}()
}

func (m *MoreScreen) LoadIssues() {
	go func() {
		res, err := m.app.client.ListIssues()
		if err != nil {
			return
		}
		m.mu.Lock()
		m.issues = res.Issues
		m.issuesLive = res.Live
		m.mu.Unlock()
		m.app.Invalidate()
	}()
}

func (m *MoreScreen) LayoutHub(gtx layout.Context) layout.Dimensions {
	u := m.app.User()
	isOwner := u != nil && u.IsOwner

	type hubItem struct {
		icon  string
		title string
		sub   string
		dest  SubScreen
	}
	community := []hubItem{
		{"news", "Tech Feed", "Live Hacker News, Dev.to & Lobste.rs", SubNews},
		{"week", "This Week", "Recently added curated picks", SubThisWeek},
		{"saved", "Saved Bookmarks", fmt.Sprintf("%d saved resources", len(m.app.store.Get().SavedSlugs)), SubSaved},
		{"submit", "Submit & Feedback", "Propose a resource or send feedback", SubSubmit},
	}
	perks := []hubItem{
		{"about", "About CampusHive", "Curation standards & 9-point rubric", SubAbout},
	}
	if isOwner {
		perks = append(perks,
			hubItem{"oss", "Open Source & Issues", "GSoC, LFX, Outreachy + Good First Issues", SubPrograms},
			hubItem{"deals", "Student Deals", "Free & discounted tools for students", SubDeals},
			hubItem{"admin", "Admin Console", "Moderate submissions & manage users", SubAdmin},
		)
	}

	allItems := append(append([]hubItem(nil), community...), perks...)
	for i, it := range allItems {
		if m.hubBtns[i].Clicked(gtx) {
			m.app.OpenSub(it.dest)
		}
	}

	if m.updChkBtn.Clicked(gtx) {
		m.app.updater.Check(true)
	}
	if m.updInstBtn.Clicked(gtx) {
		if err := m.app.updater.Install(); err != nil {
			m.app.Toast("Install error: " + err.Error())
		}
	}
	if m.themeRow.Clicked(gtx) {
		m.themeSheet = true
	}
	if m.themeClose.Clicked(gtx) {
		m.themeSheet = false
	}
	if m.logoutRow.Clicked(gtx) {
		m.app.SignOut()
	}

	th := m.app.th
	renderGroupedRow := func(clk *widget.Clickable, icon, title, sub string, iconCol, textCol color.NRGBA) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return clk.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				bg := color.NRGBA{}
				if clk.Pressed() {
					bg = th.P.Surface2
				}
				return layout.Background{}.Layout(gtx,
					func(gtx layout.Context) layout.Dimensions {
						if bg.A > 0 {
							fillBox(gtx, gtx.Constraints.Min, 0, bg)
						}
						return layout.Dimensions{Size: gtx.Constraints.Min}
					},
					func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 12, Bottom: 12, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return th.RowIcon(gtx, icon, iconCol, 20)
									})
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											l := material.Label(th.Mat, unit.Sp(14.5), title)
											l.Color = textCol
											l.Font.Weight = font.Medium
											return l.Layout(gtx)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if sub == "" {
												return layout.Dimensions{}
											}
											return layout.Inset{Top: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return th.Caption(gtx, sub)
											})
										}),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.ChevronRight(gtx, th.P.Faint, 17)
								}),
							)
						})
					},
				)
			})
		}
	}

	base := th.List(gtx, &m.list, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		themeRowWidget := func(gtx layout.Context) layout.Dimensions {
			return m.themeRow.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				bg := color.NRGBA{}
				if m.themeRow.Pressed() {
					bg = th.P.Surface2
				}
				return layout.Background{}.Layout(gtx,
					func(gtx layout.Context) layout.Dimensions {
						if bg.A > 0 {
							fillBox(gtx, gtx.Constraints.Min, 0, bg)
						}
						return layout.Dimensions{Size: gtx.Constraints.Min}
					},
					func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 12, Bottom: 12, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									sz := gtx.Dp(20)
									return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										paint.FillShape(gtx.Ops, th.P.Brand, clip.Ellipse{Max: image.Pt(sz, sz)}.Op(gtx.Ops))
										return layout.Dimensions{Size: image.Pt(sz, sz)}
									})
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											l := material.Label(th.Mat, unit.Sp(14.5), "Appearance")
											l.Color = th.P.Text
											l.Font.Weight = font.Medium
											return l.Layout(gtx)
										}),
										layout.Rigid(layout.Spacer{Height: 1}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Caption(gtx, th.Label()) }),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.ChevronRight(gtx, th.P.Faint, 17)
								}),
							)
						})
					},
				)
			})
		}

		commRows := make([]layout.Widget, 0, len(community))
		for i, it := range community {
			commRows = append(commRows, renderGroupedRow(&m.hubBtns[i], it.icon, it.title, it.sub, th.P.BrandText, th.P.Text))
		}

		perkRows := make([]layout.Widget, 0, len(perks))
		offset := len(community)
		for i, it := range perks {
			perkRows = append(perkRows, renderGroupedRow(&m.hubBtns[offset+i], it.icon, it.title, it.sub, th.P.BrandText, th.P.Text))
		}

		email := ""
		if u != nil {
			email = u.Email
		}

		return layout.Inset{Top: 14, Bottom: 24, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.GroupedSection(gtx, "APP", []layout.Widget{
						themeRowWidget,
						func(gtx layout.Context) layout.Dimensions {
							return m.layoutUpdateCard(gtx, th)
						},
					})
				}),
				layout.Rigid(layout.Spacer{Height: 18}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.GroupedSection(gtx, "COMMUNITY", commRows)
				}),
				layout.Rigid(layout.Spacer{Height: 18}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.GroupedSection(gtx, "PERKS", perkRows)
				}),
				layout.Rigid(layout.Spacer{Height: 18}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.GroupedSection(gtx, "ACCOUNT", []layout.Widget{
						renderGroupedRow(&m.logoutRow, "logout", "Sign out", email, th.P.Danger, th.P.Danger),
					})
				}),
			)
		})
	})

	if !m.themeSheet {
		return base
	}

	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions { return base }),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return th.BottomSheet(gtx, "Choose Theme", &m.themeClose, func(gtx layout.Context) layout.Dimensions {
				for i, mode := range ThemeModes {
					if m.themeOpts[i].Clicked(gtx) {
						m.app.SetTheme(mode)
						m.themeSheet = false
					}
				}
				kids := make([]layout.FlexChild, len(ThemeModes))
				for i, mode := range ThemeModes {
					idx := i
					md := mode
					active := th.Preset == md.Preset && th.Dark == md.Dark
					swatch := NewThemeFromPreset(md.Preset, md.Dark).P.Brand
					kids[idx] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return m.themeOpts[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								bg, border := th.P.Surface2, hairlineBorder(th.P.Line)
								if active {
									bg, border = th.P.BrandSoft, th.P.Brand
								}
								return th.CardBg(gtx, 12, bg, border, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											sz := gtx.Dp(18)
											return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												paint.FillShape(gtx.Ops, swatch, clip.Ellipse{Max: image.Pt(sz, sz)}.Op(gtx.Ops))
												return layout.Dimensions{Size: image.Pt(sz, sz)}
											})
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return th.Body(gtx, md.Label)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if active {
												return th.Badge(gtx, "Active", th.P.BrandSoft, th.P.BrandText)
											}
											return layout.Dimensions{}
										}),
									)
								})
							})
						})
					})
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		}),
	)
}

func (m *MoreScreen) layoutUpdateCard(gtx layout.Context, th *Theme) layout.Dimensions {
	st := m.app.updater.State()
	statusText := fmt.Sprintf("Version: %s · Auto-checks every 2 days", updater.AppVersion)
	switch st.Status {
	case updater.StatusChecking:
		statusText = "Checking GitHub Releases..."
	case updater.StatusAvailable:
		statusText = fmt.Sprintf("New version %s available!", st.LatestVersion)
	case updater.StatusUpToDate:
		statusText = fmt.Sprintf("Up to date (%s)", updater.AppVersion)
	case updater.StatusError:
		statusText = "Update check: " + st.Error
	}

	kids := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, "App Updates") }),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if st.Status != updater.StatusAvailable {
										return layout.Dimensions{}
									}
									return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										d := gtx.Dp(8)
										paint.FillShape(gtx.Ops, th.P.Success, clip.Ellipse{Max: image.Pt(d, d)}.Op(gtx.Ops))
										return layout.Dimensions{Size: image.Pt(d, d)}
									})
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 2}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Caption(gtx, statusText) }),
					)
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if st.Status == updater.StatusAvailable {
						return th.PrimaryBtn(gtx, &m.updInstBtn, "Download")
					}
					if st.Status == updater.StatusChecking {
						return th.Badge(gtx, "Checking...", th.P.BrandSoft, th.P.BrandText)
					}
					return th.SecondaryBtn(gtx, &m.updChkBtn, "Check")
				}),
			)
		}),
	}

	if st.Status == updater.StatusChecking {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(40 * time.Millisecond)})
		frac := float32(0.2 + 0.6*(0.5+0.5*math.Sin(float64(gtx.Now.UnixMilli())/240.0)))
		kids = append(kids,
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.ProgressBar(gtx, frac)
			}),
		)
	}

	return layout.Inset{Top: 12, Bottom: 12, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}

func (m *MoreScreen) LayoutNews(gtx layout.Context) layout.Dimensions {
	for i, s := range newsSources {
		if m.newsSrcBtn[i].Clicked(gtx) {
			m.newsSrc = s
		}
	}
	if m.newsRefBtn.Clicked(gtx) {
		m.LoadNews()
		m.app.Toast("Refreshing tech feed...")
	}

	m.mu.Lock()
	arts := append([]api.NewsArticle(nil), m.articles...)
	loading := m.newsLoading
	m.mu.Unlock()

	q := strings.ToLower(strings.TrimSpace(m.newsSearch.Text()))
	var filtered []api.NewsArticle
	for _, a := range arts {
		if m.newsSrc != "All" && a.Source != m.newsSrc {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(a.Title+" "+a.Tag), q) {
			continue
		}
		filtered = append(filtered, a)
	}
	if len(m.newsBtns) < len(filtered) {
		m.newsBtns = make([]widget.Clickable, len(filtered))
	}
	for i := range filtered {
		if m.newsBtns[i].Clicked(gtx) {
			openExternal(m.app, filtered[i].URL)
		}
	}

	th := m.app.th
	count := len(filtered) + 1
	showShimmer := loading && len(filtered) == 0
	if showShimmer {
		count = 4
	}
	return th.List(gtx, &m.list, count, func(gtx layout.Context, idx int) layout.Dimensions {
		if idx == 0 {
			return layout.Inset{Top: 14, Bottom: 8, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, "Tech Feed") }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SecondaryBtn(gtx, &m.newsRefBtn, "Refresh") }),
						)
					}),
					layout.Rigid(layout.Spacer{Height: 10}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &m.newsSearch, "Search articles...") }),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.FlowWrap(gtx, 6, 6, len(newsSources), func(gtx layout.Context, i int) layout.Dimensions {
							return th.Chip(gtx, &m.newsSrcBtn[i], newsSources[i], m.newsSrc == newsSources[i])
						})
					}),
				)
			})
		}
		if showShimmer {
			return layout.Inset{Top: 5, Bottom: 5, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.ShimmerCard(gtx)
			})
		}
		a := filtered[idx-1]
		return layout.Inset{Top: 5, Bottom: 5, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return m.newsBtns[idx-1].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.Badge(gtx, a.Source, th.P.BrandSoft, th.P.BrandText)
						}),
						layout.Rigid(layout.Spacer{Height: 6}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							l := material.Body1(th.Mat, a.Title)
							l.Color = th.P.Text
							l.Font.Weight = font.SemiBold
							return l.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.Caption(gtx, fmt.Sprintf("%d pts · %d comments", a.Points, a.Comments))
						}),
					)
				})
			})
		})
	})
}

func (m *MoreScreen) LayoutThisWeek(gtx layout.Context) layout.Dimensions {
	var items []data.Resource
	for _, r := range data.Resources {
		if r.IsThisWeek {
			items = append(items, r)
		}
	}
	return m.layoutResourceList(gtx, "This Week", "Recently added curated resources.", items, false)
}

func (m *MoreScreen) LayoutSaved(gtx layout.Context) layout.Dimensions {
	if m.savedClearBtn.Clicked(gtx) {
		m.app.store.ClearSaved()
		m.app.Toast("Cleared saved bookmarks")
	}
	slugs := m.app.store.Get().SavedSlugs
	var items []data.Resource
	for _, sl := range slugs {
		if r, ok := data.ResourceBySlug(sl); ok {
			items = append(items, r)
		}
	}
	return m.layoutResourceList(gtx, "Saved Bookmarks", fmt.Sprintf("%d saved locally on this device.", len(items)), items, len(items) > 0)
}

func (m *MoreScreen) layoutResourceList(gtx layout.Context, title, sub string, items []data.Resource, showClear bool) layout.Dimensions {
	if len(m.resItemBtns) < len(items) {
		m.resItemBtns = make([]widget.Clickable, len(items))
	}
	for i := range items {
		if m.resItemBtns[i].Clicked(gtx) {
			m.app.OpenResource(items[i])
		}
	}
	th := m.app.th
	return th.List(gtx, &m.list, len(items)+1, func(gtx layout.Context, idx int) layout.Dimensions {
		if idx == 0 {
			return layout.Inset{Top: 14, Bottom: 8, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, title) }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if !showClear {
									return layout.Dimensions{}
								}
								return th.DangerBtn(gtx, &m.savedClearBtn, "Clear All")
							}),
						)
					}),
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, sub) }),
				)
			})
		}
		r := items[idx-1]
		return layout.Inset{Top: 5, Bottom: 5, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return m.resItemBtns[idx-1].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, r.Title) }),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, r.Summary) }),
					)
				})
			})
		})
	})
}

func (m *MoreScreen) LayoutSubmit(gtx layout.Context) layout.Dimensions {
	if m.subShelfBtn.Clicked(gtx) {
		m.pickerKind = "shelf"
	}
	types := exploreTypes[1:]
	if m.subTypeBtn.Clicked(gtx) {
		m.pickerKind = "type"
	}
	prices := explorePricing[1:]
	if m.subPriceBtn.Clicked(gtx) {
		m.pickerKind = "price"
	}
	if m.fbCatBtn.Clicked(gtx) {
		m.pickerKind = "fbcat"
	}
	if m.pickerClose.Clicked(gtx) {
		m.pickerKind = ""
	}
	if m.subSendBtn.Clicked(gtx) {
		req := api.CreateSubmissionRequest{
			Title:   strings.TrimSpace(m.subTitleEd.Text()),
			URL:     strings.TrimSpace(m.subURLEd.Text()),
			Shelf:   data.Shelves[m.subShelfIdx].Slug,
			Type:    types[m.subTypeIdx],
			Pricing: prices[m.subPriceIdx],
			Note:    strings.TrimSpace(m.subNoteEd.Text()),
		}
		go func() {
			_, err := m.app.client.CreateSubmission(req)
			if err != nil {
				m.app.Toast("Submit error: " + err.Error())
				return
			}
			m.subTitleEd.SetText("")
			m.subURLEd.SetText("")
			m.subNoteEd.SetText("")
			m.app.ShowSuccessSheet("Submitted for Review!", "Your resource is queued for owner approval.", "Done")
			m.app.explore.LoadSubmissions()
		}()
	}

	if m.fbSendBtn.Clicked(gtx) {
		cat := fbCategories[m.fbCatIdx]
		msg := strings.TrimSpace(m.fbMsgEd.Text())
		go func() {
			if err := m.app.client.SubmitFeedback(cat, msg); err != nil {
				m.app.Toast("Feedback error: " + err.Error())
				return
			}
			m.fbMsgEd.SetText("")
			m.app.ShowSuccessSheet("Feedback Sent!", "Thanks for helping us improve CampusHive.", "Back to App")
		}()
	}

	th := m.app.th
	base := th.List(gtx, &m.list, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.Inset{Top: 14, Bottom: 92, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, "Submit a Resource") }),
							layout.Rigid(layout.Spacer{Height: 10}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &m.subTitleEd, "Title") }),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &m.subURLEd, "https://...") }),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &m.subNoteEd, "Why is it great? (optional)") }),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.SecondaryBtn(gtx, &m.subShelfBtn, "Shelf: "+data.Shelves[m.subShelfIdx].Name+"  v")
							}),
							layout.Rigid(layout.Spacer{Height: 6}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return th.SecondaryBtn(gtx, &m.subTypeBtn, "Type: "+types[m.subTypeIdx]+"  v")
									}),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return th.SecondaryBtn(gtx, &m.subPriceBtn, "Price: "+prices[m.subPriceIdx]+"  v")
									}),
								)
							}),
							layout.Rigid(layout.Spacer{Height: 10}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.PrimaryBtn(gtx, &m.subSendBtn, "Submit Resource") }),
						)
					})
				}),
				layout.Rigid(layout.Spacer{Height: 14}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, "Send Feedback") }),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.SecondaryBtn(gtx, &m.fbCatBtn, "Category: "+fbCategories[m.fbCatIdx]+"  v")
							}),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.InputBox(gtx, &m.fbMsgEd, "Write your feedback (min 5 chars)...") }),
							layout.Rigid(layout.Spacer{Height: 10}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.PrimaryBtn(gtx, &m.fbSendBtn, "Send Feedback") }),
						)
					})
				}),
			)
		})
	})

	if m.pickerKind == "" {
		return base
	}

	var title string
	var opts []string
	var activeIdx int
	switch m.pickerKind {
	case "shelf":
		title = "Select Shelf"
		activeIdx = m.subShelfIdx
		for _, s := range data.Shelves {
			opts = append(opts, s.Name)
		}
	case "type":
		title = "Select Format"
		activeIdx = m.subTypeIdx
		opts = types
	case "price":
		title = "Select Pricing"
		activeIdx = m.subPriceIdx
		opts = prices
	case "fbcat":
		title = "Select Category"
		activeIdx = m.fbCatIdx
		opts = fbCategories
	}

	if len(m.pickerBtns) < len(opts) {
		m.pickerBtns = make([]widget.Clickable, len(opts))
	}
	for i := range opts {
		if m.pickerBtns[i].Clicked(gtx) {
			switch m.pickerKind {
			case "shelf":
				m.subShelfIdx = i
			case "type":
				m.subTypeIdx = i
			case "price":
				m.subPriceIdx = i
			case "fbcat":
				m.fbCatIdx = i
			}
			m.pickerKind = ""
		}
	}

	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions { return base }),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return th.BottomSheet(gtx, title, &m.pickerClose, func(gtx layout.Context) layout.Dimensions {
				maxH := gtx.Dp(320)
				if gtx.Constraints.Max.Y > maxH {
					gtx.Constraints.Max.Y = maxH
				}
				return th.List(gtx, &m.pickerList, len(opts), func(gtx layout.Context, idx int) layout.Dimensions {
					active := idx == activeIdx
					return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return m.pickerBtns[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							bg, border := th.P.Surface2, hairlineBorder(th.P.Line)
							if active {
								bg, border = th.P.BrandSoft, th.P.Brand
							}
							return th.CardBg(gtx, 12, bg, border, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return th.Body(gtx, opts[idx])
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if active {
											return th.Badge(gtx, "Selected", th.P.BrandSoft, th.P.BrandText)
										}
										return layout.Dimensions{}
									}),
								)
							})
						})
					})
				})
			})
		}),
	)
}

func (m *MoreScreen) LayoutPrograms(gtx layout.Context) layout.Dimensions {
	for i, p := range data.Programs {
		if m.progBtns[i].Clicked(gtx) {
			openExternal(m.app, p.URL)
		}
	}
	m.mu.Lock()
	issues := append([]api.GitHubIssue(nil), m.issues...)
	m.mu.Unlock()

	if len(m.issueBtns) < len(issues) {
		m.issueBtns = make([]widget.Clickable, len(issues))
	}
	for i := range issues {
		if m.issueBtns[i].Clicked(gtx) {
			openExternal(m.app, issues[i].URL)
		}
	}

	th := m.app.th
	total := len(data.Programs) + len(issues) + 1
	return th.List(gtx, &m.list, total, func(gtx layout.Context, idx int) layout.Dimensions {
		if idx == 0 {
			return layout.Inset{Top: 14, Bottom: 8, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.H1(gtx, "Open Source & Good First Issues")
			})
		}
		if idx <= len(data.Programs) {
			p := data.Programs[idx-1]
			return layout.Inset{Top: 5, Bottom: 5, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return m.progBtns[idx-1].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return th.Badge(gtx, fmt.Sprintf("%s · %s", p.Status, p.Stipend), th.P.SuccessSoft, th.P.Success)
							}),
							layout.Rigid(layout.Spacer{Height: 6}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, p.Title) }),
							layout.Rigid(layout.Spacer{Height: 4}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, p.Description) }),
							layout.Rigid(layout.Spacer{Height: 4}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Caption(gtx, p.Timeline) }),
						)
					})
				})
			})
		}

		isIdx := idx - 1 - len(data.Programs)
		is := issues[isIdx]
		return layout.Inset{Top: 5, Bottom: 5, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return m.issueBtns[isIdx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, is.Repo, th.P.BrandSoft, th.P.BrandText) }),
						layout.Rigid(layout.Spacer{Height: 6}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Body(gtx, is.Title) }),
					)
				})
			})
		})
	})
}

func (m *MoreScreen) LayoutDeals(gtx layout.Context) layout.Dimensions {
	for i, c := range data.DealCategories {
		if m.dealCatBtns[i].Clicked(gtx) {
			m.dealCat = c
		}
	}
	if m.dealFreeBtn.Clicked(gtx) {
		m.dealFreeOnly = !m.dealFreeOnly
	}

	var filtered []data.StudentDeal
	for _, d := range data.StudentDeals {
		if m.dealCat != "All" && d.Category != m.dealCat {
			continue
		}
		if m.dealFreeOnly && !d.IsFree {
			continue
		}
		filtered = append(filtered, d)
	}
	if len(m.dealBtns) < len(filtered) {
		m.dealBtns = make([]widget.Clickable, len(filtered))
	}
	for i := range filtered {
		if m.dealBtns[i].Clicked(gtx) {
			openExternal(m.app, filtered[i].URL)
		}
	}

	th := m.app.th
	return th.List(gtx, &m.list, len(filtered)+1, func(gtx layout.Context, idx int) layout.Dimensions {
		if idx == 0 {
			return layout.Inset{Top: 14, Bottom: 8, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, "Student Deals") }),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Chip(gtx, &m.dealFreeBtn, "Free Only", m.dealFreeOnly)
					}),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.FlowWrap(gtx, 6, 6, len(data.DealCategories), func(gtx layout.Context, i int) layout.Dimensions {
							return th.Chip(gtx, &m.dealCatBtns[i], data.DealCategories[i], m.dealCat == data.DealCategories[i])
						})
					}),
				)
			})
		}
		d := filtered[idx-1]
		return layout.Inset{Top: 5, Bottom: 5, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return m.dealBtns[idx-1].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.Badge(gtx, fmt.Sprintf("%s · %s · %s", d.Provider, d.Badge, d.Region), th.P.BrandSoft, th.P.BrandText)
						}),
						layout.Rigid(layout.Spacer{Height: 6}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, d.Title) }),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, d.Summary) }),
					)
				})
			})
		})
	})
}

func (m *MoreScreen) LayoutAbout(gtx layout.Context) layout.Dimensions {
	th := m.app.th
	return th.List(gtx, &m.list, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, "About CampusHive") }),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Muted(gtx, "CampusHive curates learning resources, semester PYQs, hackathons, open-source programs, and campus tools for student engineers.")
					}),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H2(gtx, "9-Point Curation Rubric") }),
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.Muted(gtx, "Every resource is scored across Depth (0-3), Clarity (0-3), and Practicality (0-3).")
					}),
				)
			})
		})
	})
}
