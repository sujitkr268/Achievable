package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"sync"
	"time"

	"campushive/mobile/internal/api"
	"campushive/mobile/internal/data"
	"campushive/mobile/internal/store"
	"campushive/mobile/internal/updater"
	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type Tab int

const (
	TabExplore Tab = iota
	TabPaths
	TabCampus
	TabHackathons
	TabMore
)

type SubScreen int

const (
	SubNone SubScreen = iota
	SubResourceDetail
	SubNews
	SubThisWeek
	SubSaved
	SubSubmit
	SubPrograms
	SubDeals
	SubAbout
	SubAdmin
)

type navEntry struct {
	tab       Tab
	sub       SubScreen
	detailRes data.Resource
}

type App struct {
	win    *app.Window
	store   *store.Store
	client  *api.Client
	updater *updater.Updater
	th      *Theme

	mu          sync.Mutex
	user        *api.AuthUser
	checking    bool
	statusToast string
	toastUntil  time.Time

	tab       Tab
	sub       SubScreen
	detailRes data.Resource
	history   []navEntry
	animStart time.Time
	animDir   int // 1 = forward/right, -1 = back/left

	navBtns   [5]widget.Clickable
	backBtn   widget.Clickable
	avatarBtn widget.Clickable

	avatarMu     sync.Mutex
	avatarURL    string
	avatarImg    paint.ImageOp
	avatarLoaded bool

	login      *LoginScreen
	explore    *ExploreScreen
	paths      *PathsScreen
	campus     *CampusScreen
	hackathons *HackathonsScreen
	more       *MoreScreen
	admin      *AdminScreen

	detailOpenBtn  widget.Clickable
	detailSaveBtn  widget.Clickable
	detailList     widget.List
	installUpdBtn  widget.Clickable
	dismissUpdBtn  widget.Clickable
	hideUpdBanner  bool
	miniGame       *MiniGame

	sheetOpen     bool
	sheetTitle    string
	sheetSubtitle string
	sheetCTA      string
	sheetStart    time.Time
	sheetBtn      widget.Clickable
	sheetScrim    widget.Clickable

	hbCancel context.CancelFunc
}

func NewApp(w *app.Window) *App {
	st := store.Load()
	cfg := st.Get()
	cl := api.NewClient(cfg.BackendURL, cfg.SessionToken)

	a := &App{
		win:        w,
		store:      st,
		client:     cl,
		th:         NewThemeFromPreset(cfg.ThemePreset, cfg.DarkMode),
		detailList: widget.List{List: layout.List{Axis: layout.Vertical}},
		miniGame:   NewMiniGame(),
	}
	a.login = NewLoginScreen(a)
	a.explore = NewExploreScreen(a)
	a.paths = NewPathsScreen(a)
	a.campus = NewCampusScreen(a)
	a.hackathons = NewHackathonsScreen(a)
	a.more = NewMoreScreen(a)
	a.admin = NewAdminScreen(a)
	a.updater = updater.New(st, a.Invalidate)

	a.win.Option(
		app.StatusColor(a.th.P.Surface),
		app.NavigationColor(a.th.P.Surface),
	)
	// Pre-warm the Render backend on launch so cold starts finish sooner.
	go func() { _, _ = cl.Health() }()
	a.checkSession()
	a.updater.StartChecks()
	return a
}

func (a *App) SetTheme(m ThemeMode) {
	a.store.SetThemePreset(m.Preset)
	a.store.SetDarkMode(m.Dark)
	a.th = NewThemeFromPreset(m.Preset, m.Dark)
	a.win.Option(
		app.StatusColor(a.th.P.Surface),
		app.NavigationColor(a.th.P.Surface),
	)
	a.Toast("Theme: " + m.Label)
}

func (a *App) CycleTheme() {
	a.SetTheme(NextThemeMode(a.th.Preset, a.th.Dark))
}

func (a *App) Invalidate() {
	a.win.Invalidate()
}

func (a *App) Toast(msg string) {
	a.mu.Lock()
	a.statusToast = msg
	a.toastUntil = time.Now().Add(4 * time.Second)
	a.mu.Unlock()
	a.Invalidate()
}

// ShowSuccessSheet presents a springy bottom confirmation sheet with a CTA button.
func (a *App) ShowSuccessSheet(title, subtitle, cta string) {
	a.mu.Lock()
	a.sheetOpen = true
	a.sheetTitle = title
	a.sheetSubtitle = subtitle
	if cta == "" {
		cta = "Done"
	}
	a.sheetCTA = cta
	a.sheetStart = time.Now()
	a.mu.Unlock()
	a.Invalidate()
}

func (a *App) User() *api.AuthUser {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.user
}

func (a *App) checkSession() {
	tok := a.client.Token()
	if tok == "" {
		return
	}
	a.mu.Lock()
	a.checking = true
	a.mu.Unlock()
	go func() {
		u, err := a.client.Me()
		a.mu.Lock()
		a.checking = false
		if err == nil && u != nil {
			a.user = u
		} else {
			a.user = nil
		}
		a.mu.Unlock()
		if u != nil {
			a.onAuthenticated()
		}
		a.Invalidate()
	}()
}

func (a *App) onAuthenticated() {
	if u := a.User(); u != nil && u.Image != nil && *u.Image != "" {
		a.loadAvatar(*u.Image)
	}
	a.startHeartbeat()
	a.explore.LoadSubmissions()
	a.campus.LoadAll()
	a.hackathons.LoadLive()
}

func (a *App) loadAvatar(rawURL string) {
	a.avatarMu.Lock()
	if rawURL == "" || a.avatarURL == rawURL {
		a.avatarMu.Unlock()
		return
	}
	a.avatarURL = rawURL
	a.avatarMu.Unlock()

	go func() {
		cl := &http.Client{Timeout: 10 * time.Second}
		resp, err := cl.Get(rawURL)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		img, _, err := image.Decode(resp.Body)
		if err != nil {
			return
		}
		a.avatarMu.Lock()
		a.avatarImg = paint.NewImageOp(img)
		a.avatarLoaded = true
		a.avatarMu.Unlock()
		a.Invalidate()
	}()
}

func (a *App) startHeartbeat() {
	if a.hbCancel != nil {
		a.hbCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.hbCancel = cancel
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if a.User() != nil {
					_ = a.client.Heartbeat(30)
				}
			}
		}
	}()
}

func (a *App) SignOut() {
	if a.hbCancel != nil {
		a.hbCancel()
	}
	go func() { _ = a.client.Logout() }()
	a.client.SetToken("")
	a.store.SetToken("")
	a.mu.Lock()
	a.user = nil
	a.tab = TabExplore
	a.sub = SubNone
	a.mu.Unlock()
	a.Invalidate()
}

func (a *App) triggerAnim(dir int) {
	a.animStart = time.Now()
	a.animDir = dir
}

func (a *App) pushHistory() {
	cur := navEntry{tab: a.tab, sub: a.sub, detailRes: a.detailRes}
	if n := len(a.history); n > 0 && a.history[n-1].tab == cur.tab && a.history[n-1].sub == cur.sub && a.history[n-1].detailRes.Slug == cur.detailRes.Slug {
		return
	}
	a.history = append(a.history, cur)
	if len(a.history) > 32 {
		a.history = a.history[len(a.history)-32:]
	}
}

func (a *App) GoBack() bool {
	a.mu.Lock()
	if a.sheetOpen {
		a.sheetOpen = false
		a.mu.Unlock()
		return true
	}
	a.mu.Unlock()
	if a.login != nil && a.login.showMenu {
		a.login.showMenu = false
		return true
	}
	if a.explore != nil && a.explore.showFilters {
		a.explore.showFilters = false
		return true
	}
	if len(a.history) > 0 {
		prev := a.history[len(a.history)-1]
		a.history = a.history[:len(a.history)-1]
		a.tab = prev.tab
		a.sub = prev.sub
		a.detailRes = prev.detailRes
		a.triggerAnim(-1)
		return true
	}
	if a.sub != SubNone {
		a.sub = SubNone
		a.triggerAnim(-1)
		return true
	}
	if a.tab != TabExplore {
		a.tab = TabExplore
		a.triggerAnim(-1)
		return true
	}
	return false
}

func (a *App) OpenResource(r data.Resource) {
	a.pushHistory()
	a.detailRes = r
	a.sub = SubResourceDetail
	a.triggerAnim(1)
	a.Invalidate()
}

func (a *App) OpenSub(sub SubScreen) {
	a.pushHistory()
	a.sub = sub
	a.triggerAnim(1)
	switch sub {
	case SubNews:
		a.more.LoadNews()
	case SubPrograms:
		a.more.LoadIssues()
	case SubSubmit:
		a.explore.LoadSubmissions()
	case SubAdmin:
		a.admin.LoadAll()
	}
	a.Invalidate()
}

func (a *App) Layout(gtx layout.Context, insets app.Insets) layout.Dimensions {
	paint.Fill(gtx.Ops, a.th.P.Bg)

	return layout.Inset{
		Top:    insets.Top,
		Bottom: insets.Bottom,
		Left:   insets.Left,
		Right:  insets.Right,
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return a.layoutRoot(gtx)
	})
}

func (a *App) layoutRoot(gtx layout.Context) layout.Dimensions {

	// Intercept Android hardware back button and Escape key
	event.Op(gtx.Ops, a)
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameBack},
			key.Filter{Name: key.NameEscape},
		)
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			a.GoBack()
		}
	}

	if a.avatarBtn.Clicked(gtx) {
		if a.tab != TabMore || a.sub != SubNone {
			a.pushHistory()
			a.tab = TabMore
			a.sub = SubNone
			a.triggerAnim(1)
		}
	}
	if a.backBtn.Clicked(gtx) {
		a.GoBack()
	}
	for i := range a.navBtns {
		if a.navBtns[i].Clicked(gtx) {
			newTab := Tab(i)
			if newTab != a.tab || a.sub != SubNone {
				a.pushHistory()
				dir := 1
				if newTab < a.tab {
					dir = -1
				}
				a.tab = newTab
				a.sub = SubNone
				a.triggerAnim(dir)
			}
		}
	}

	u := a.User()
	a.mu.Lock()
	checking := a.checking
	toast := a.statusToast
	toastValid := time.Now().Before(a.toastUntil)
	a.mu.Unlock()

	if u == nil {
		if checking {
			return layout.Inset{Top: 48, Bottom: 24, Left: 20, Right: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.th.BrandMark(gtx, 56)
					}),
					layout.Rigid(layout.Spacer{Height: 14}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.th.H2(gtx, "Connecting to CampusHive...")
					}),
					layout.Rigid(layout.Spacer{Height: 6}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.th.Caption(gtx, "Waking up the backend server — play while you wait!")
					}),
					layout.Rigid(layout.Spacer{Height: 20}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.miniGame.Layout(gtx, a.th)
					}),
				)
			})
		}
		return a.login.Layout(gtx)
	}

	if a.installUpdBtn.Clicked(gtx) {
		if err := a.updater.Install(); err != nil {
			a.Toast("Install error: " + err.Error())
		}
	}
	if a.dismissUpdBtn.Clicked(gtx) {
		a.hideUpdBanner = true
	}

	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.layoutTopBar(gtx, u)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					const animDur = 240 * time.Millisecond
					elapsed := gtx.Now.Sub(a.animStart)
					var offX, offY int
					if !a.animStart.IsZero() && elapsed < animDur {
						p := easeOutCubic(float32(elapsed) / float32(animDur))
						if a.sub != SubNone {
							dist := gtx.Dp(110)
							if a.animDir < 0 {
								dist = -gtx.Dp(40)
							}
							offY = int(float32(dist) * (1 - p))
						} else {
							dist := gtx.Dp(28)
							if a.animDir < 0 {
								dist = -dist
							}
							offX = int(float32(dist) * (1 - p))
						}
						gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(16 * time.Millisecond)})
					}
					tr := op.Offset(image.Pt(offX, offY)).Push(gtx.Ops)
					dims := a.layoutBody(gtx)
					tr.Pop()
					return dims
				}),
			)
		}),
		// Floating Pill Bottom Navigation Dock
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return layout.S.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.layoutFloatingDock(gtx)
			})
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if !toastValid || toast == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 64, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.th.CardBg(gtx, 12, a.th.P.Surface2, a.th.P.Brand, func(gtx layout.Context) layout.Dimensions {
					return a.th.Body(gtx, toast)
				})
			})
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return a.layoutSuccessSheet(gtx)
		}),
	)
}

func userInitials(name, email string) string {
	parts := strings.Fields(strings.TrimSpace(name))
	if len(parts) >= 2 {
		return strings.ToUpper(parts[0][:1] + parts[1][:1])
	}
	if len(parts) == 1 && len(parts[0]) >= 1 {
		return strings.ToUpper(parts[0][:1])
	}
	if email != "" {
		return strings.ToUpper(email[:1])
	}
	return "U"
}

func (a *App) layoutTopBar(gtx layout.Context, u *api.AuthUser) layout.Dimensions {
	barH := gtx.Dp(56)
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			sz := image.Pt(gtx.Constraints.Max.X, barH)
			fillBox(gtx, sz, 0, a.th.P.Surface)
			off := op.Offset(image.Pt(0, barH-gtx.Dp(1))).Push(gtx.Ops)
			paint.FillShape(gtx.Ops, hairlineBorder(a.th.P.Line), clipRect(image.Pt(sz.X, gtx.Dp(1))))
			off.Pop()
			return layout.Dimensions{Size: sz}
		},
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = barH
			gtx.Constraints.Max.Y = barH
			return layout.Inset{Left: 16, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = 0
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if a.sub != SubNone {
							return a.backBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.th.BackArrow(gtx, a.th.P.Text, 22)
								})
							})
						}
						return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return a.th.BrandMark(gtx, 26)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						title := "CampusHive"
						switch a.sub {
						case SubResourceDetail:
							title = "Resource"
						case SubNews:
							title = "Tech Feed"
						case SubThisWeek:
							title = "This Week"
						case SubSaved:
							title = "Saved"
						case SubSubmit:
							title = "Submit & Feedback"
						case SubPrograms:
							title = "Open Source"
						case SubDeals:
							title = "Student Deals"
						case SubAbout:
							title = "About"
						case SubAdmin:
							title = "Admin Console"
						}
						l := material.Label(a.th.Mat, unit.Sp(17), title)
						l.Color = a.th.P.Text
						l.Font.Weight = font.Bold
						l.MaxLines = 1
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						initials := userInitials(u.Name, u.Email)
						a.avatarMu.Lock()
						hasImg := a.avatarLoaded
						imgOp := a.avatarImg
						a.avatarMu.Unlock()

						return a.avatarBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							touch := gtx.Dp(48)
							circ := gtx.Dp(34)
							return layout.Stack{Alignment: layout.Center}.Layout(gtx,
								layout.Expanded(func(gtx layout.Context) layout.Dimensions {
									return layout.Dimensions{Size: image.Pt(touch, touch)}
								}),
								layout.Stacked(func(gtx layout.Context) layout.Dimensions {
									if hasImg {
										cl := clip.Ellipse{Max: image.Pt(circ, circ)}.Push(gtx.Ops)
										dims := widget.Image{Src: imgOp, Fit: widget.Cover}.Layout(layout.Context{
											Ops:         gtx.Ops,
											Now:         gtx.Now,
											Metric:      gtx.Metric,
											Constraints: layout.Exact(image.Pt(circ, circ)),
										})
										cl.Pop()
										strokeBox(gtx, image.Pt(circ, circ), 17, hairlineBorder(a.th.P.Line), 1)
										return dims
									}
									return layout.Stack{Alignment: layout.Center}.Layout(gtx,
										layout.Expanded(func(gtx layout.Context) layout.Dimensions {
											paint.FillShape(gtx.Ops, a.th.P.BrandSoft, clip.Ellipse{Max: image.Pt(circ, circ)}.Op(gtx.Ops))
											return layout.Dimensions{Size: image.Pt(circ, circ)}
										}),
										layout.Stacked(func(gtx layout.Context) layout.Dimensions {
											l := material.Caption(a.th.Mat, initials)
											l.Color = a.th.P.BrandText
											l.Font.Weight = font.Bold
											return l.Layout(gtx)
										}),
									)
								}),
							)
						})
					}),
				)
				})
			})
		},
	)
}

func (a *App) layoutBody(gtx layout.Context) layout.Dimensions {
	switch a.sub {
	case SubResourceDetail:
		return a.layoutResourceDetail(gtx)
	case SubNews:
		return a.more.LayoutNews(gtx)
	case SubThisWeek:
		return a.more.LayoutThisWeek(gtx)
	case SubSaved:
		return a.more.LayoutSaved(gtx)
	case SubSubmit:
		return a.more.LayoutSubmit(gtx)
	case SubPrograms:
		return a.more.LayoutPrograms(gtx)
	case SubDeals:
		return a.more.LayoutDeals(gtx)
	case SubAbout:
		return a.more.LayoutAbout(gtx)
	case SubAdmin:
		return a.admin.Layout(gtx)
	}

	switch a.tab {
	case TabExplore:
		return a.explore.Layout(gtx)
	case TabPaths:
		return a.paths.Layout(gtx)
	case TabCampus:
		return a.campus.Layout(gtx)
	case TabHackathons:
		return a.hackathons.Layout(gtx)
	case TabMore:
		return a.more.LayoutHub(gtx)
	}
	return layout.Dimensions{}
}

func (a *App) layoutFloatingDock(gtx layout.Context) layout.Dimensions {
	labels := [5]string{"Explore", "Paths", "Campus", "Hacks", "More"}
	return layout.Inset{Bottom: 14, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		if maxW := gtx.Dp(480); gtx.Constraints.Max.X > maxW {
			gtx.Constraints.Max.X = maxW
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Background{}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				fillBox(gtx, gtx.Constraints.Min, 28, a.th.P.Surface)
				strokeBox(gtx, gtx.Constraints.Min, 28, hairlineBorder(a.th.P.Line), 1)
				return layout.Dimensions{Size: gtx.Constraints.Min}
			},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					children := make([]layout.FlexChild, 5)
					for i := range 5 {
						idx := i
						active := a.sub == SubNone && a.tab == Tab(idx)
						children[idx] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.navBtns[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								bg := color.NRGBA{}
								fg := a.th.P.Muted
								if active {
									bg = a.th.P.BrandSoft
									fg = a.th.P.BrandText
								}
								return layout.Background{}.Layout(gtx,
									func(gtx layout.Context) layout.Dimensions {
										if bg.A > 0 {
											fillBox(gtx, gtx.Constraints.Min, 22, bg)
										}
										return layout.Dimensions{Size: gtx.Constraints.Min}
									},
									func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Top: 8, Bottom: 8, Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												hasUpdateDot := idx == int(TabMore) && a.updater.State().Status == updater.StatusAvailable
												drawIconWithDot := func(gtx layout.Context, sz unit.Dp) layout.Dimensions {
													if !hasUpdateDot {
														return a.th.NavIcon(gtx, idx, fg, sz)
													}
													return layout.Stack{Alignment: layout.NE}.Layout(gtx,
														layout.Stacked(func(gtx layout.Context) layout.Dimensions {
															return a.th.NavIcon(gtx, idx, fg, sz)
														}),
														layout.Stacked(func(gtx layout.Context) layout.Dimensions {
															d := gtx.Dp(7)
															paint.FillShape(gtx.Ops, a.th.P.Success, clip.Ellipse{Max: image.Pt(d, d)}.Op(gtx.Ops))
															return layout.Dimensions{Size: image.Pt(d, d)}
														}),
													)
												}
												if active {
													return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
														layout.Rigid(func(gtx layout.Context) layout.Dimensions {
															return drawIconWithDot(gtx, 18)
														}),
														layout.Rigid(layout.Spacer{Width: 5}.Layout),
														layout.Rigid(func(gtx layout.Context) layout.Dimensions {
															l := material.Caption(a.th.Mat, labels[idx])
															l.Color = fg
															l.Font.Weight = font.SemiBold
															l.MaxLines = 1
															return l.Layout(gtx)
														}),
													)
												}
												return drawIconWithDot(gtx, 20)
											})
										})
									},
								)
							})
						})
					}
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
				})
			},
		)
		})
	})
}

func (a *App) layoutResourceDetail(gtx layout.Context) layout.Dimensions {
	r := a.detailRes
	saved := a.store.IsSaved(r.Slug)
	if a.detailOpenBtn.Clicked(gtx) {
		openExternal(a, r.URL)
	}
	if a.detailSaveBtn.Clicked(gtx) {
		nowSaved := a.store.ToggleSaved(r.Slug)
		if nowSaved {
			a.Toast("Saved to bookmarks")
		} else {
			a.Toast("Removed from bookmarks")
		}
	}

	return a.th.List(gtx, &a.detailList, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.Badge(gtx, fmt.Sprintf("%s · %s · %s", data.ShelfName(r.Shelf), r.Type, r.Pricing), a.th.P.BrandSoft, a.th.P.BrandText)
							}),
							layout.Rigid(layout.Spacer{Height: 10}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.H1(gtx, r.Title)
							}),
							layout.Rigid(layout.Spacer{Height: 4}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.Caption(gtx, fmt.Sprintf("%s · Rubric Score: %d/9", r.Domain, r.Score))
							}),
							layout.Rigid(layout.Spacer{Height: 12}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.Body(gtx, r.Summary)
							}),
							layout.Rigid(layout.Spacer{Height: 14}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return a.th.PrimaryBtn(gtx, &a.detailOpenBtn, "Open Resource")
									}),
									layout.Rigid(layout.Spacer{Width: 10}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										lbl := "Save"
										if saved {
											lbl = "Saved"
										}
										return a.th.SecondaryBtn(gtx, &a.detailSaveBtn, lbl)
									}),
								)
							}),
						)
					})
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.H2(gtx, "Editorial Review")
							}),
							layout.Rigid(layout.Spacer{Height: 6}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.Muted(gtx, r.Review)
							}),
						)
					})
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.th.Card(gtx, 16, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.th.CircularGauge(gtx, float32(r.Score)/9.0, 62, a.th.P.Success, fmt.Sprintf("%d/9", r.Score))
							}),
							layout.Rigid(layout.Spacer{Width: 14}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.th.H2(gtx, "9-Point Rubric")
									}),
									layout.Rigid(layout.Spacer{Height: 4}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.th.Muted(gtx, "Depth, Clarity & Practicality combined curation score.")
									}),
								)
							}),
						)
					})
				}),
			)
		})
	})
}

func (a *App) layoutSuccessSheet(gtx layout.Context) layout.Dimensions {
	a.mu.Lock()
	open := a.sheetOpen
	title := a.sheetTitle
	subtitle := a.sheetSubtitle
	cta := a.sheetCTA
	start := a.sheetStart
	a.mu.Unlock()

	if !open {
		return layout.Dimensions{}
	}

	if a.sheetBtn.Clicked(gtx) || a.sheetScrim.Clicked(gtx) {
		a.mu.Lock()
		a.sheetOpen = false
		a.mu.Unlock()
		a.Invalidate()
		return layout.Dimensions{}
	}

	const sheetDur = 280 * time.Millisecond
	elapsed := gtx.Now.Sub(start)
	p := float32(1)
	if !start.IsZero() && elapsed < sheetDur {
		p = easeOutCubic(float32(elapsed) / float32(sheetDur))
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(16 * time.Millisecond)})
	}

	scrimAlpha := uint8(150 * p)
	gtx.Constraints.Min = gtx.Constraints.Max
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return a.sheetScrim.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				paint.FillShape(gtx.Ops, color.NRGBA{R: 0, G: 0, B: 0, A: scrimAlpha}, clipRect(gtx.Constraints.Max))
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return layout.S.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				offY := int(float32(gtx.Dp(260)) * (1 - p))
				tr := op.Offset(image.Pt(0, offY)).Push(gtx.Ops)
				defer tr.Pop()

				return layout.Inset{Left: 12, Right: 12, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if maxW := gtx.Dp(480); gtx.Constraints.Max.X > maxW {
						gtx.Constraints.Max.X = maxW
					}
					return a.th.CardBg(gtx, 28, a.th.P.Surface, a.th.P.Line, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 12, Bottom: 10, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.th.Badge(gtx, "SUCCESS", a.th.P.SuccessSoft, a.th.P.Success)
								}),
								layout.Rigid(layout.Spacer{Height: 14}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.th.H1(gtx, title)
								}),
								layout.Rigid(layout.Spacer{Height: 6}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.th.Muted(gtx, subtitle)
								}),
								layout.Rigid(layout.Spacer{Height: 20}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.th.PrimaryBtn(gtx, &a.sheetBtn, cta)
								}),
							)
						})
					})
				})
			})
		}),
	)
}
