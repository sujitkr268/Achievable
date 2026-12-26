package ui

import (
	"fmt"
	"strings"
	"sync"

	"campushive/mobile/internal/api"
	"campushive/mobile/internal/data"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type HackathonsScreen struct {
	app  *App
	list widget.List

	mu       sync.Mutex
	live     bool
	loading  bool
	loadErr  string
	hacks    []api.Hackathon
	syncedAt string

	region     string
	showEnded  bool
	regBtns    []widget.Clickable
	endedBtn   widget.Clickable
	refreshBtn widget.Clickable
	itemBtns   []widget.Clickable
}

var hackRegions = []string{"All", "Online", "India", "USA", "Canada", "Europe", "Asia-Pacific"}

func NewHackathonsScreen(a *App) *HackathonsScreen {
	initial := a.store.Get().CachedHackathons
	if len(initial) == 0 {
		initial = append([]api.Hackathon(nil), data.StaticHackathons...)
	} else {
		// Upgrade any cached fallback entries that still hold generic portal URLs.
		byID := make(map[string]string, len(data.StaticHackathons))
		for _, s := range data.StaticHackathons {
			byID[s.ID] = s.URL
		}
		for i := range initial {
			if updated, ok := byID[initial[i].ID]; ok {
				initial[i].URL = updated
			}
		}
	}
	return &HackathonsScreen{
		app:     a,
		list:    widget.List{List: layout.List{Axis: layout.Vertical}},
		hacks:   initial,
		region:  "All",
		regBtns: make([]widget.Clickable, len(hackRegions)),
	}
}

func (h *HackathonsScreen) LoadLive() {
	h.mu.Lock()
	if h.loading {
		h.mu.Unlock()
		return
	}
	h.loading = true
	h.loadErr = ""
	h.mu.Unlock()
	h.app.Invalidate()

	go func() {
		res, err := h.app.client.ListHackathons()
		if err != nil {
			h.mu.Lock()
			h.loading = false
			h.loadErr = "Offline or waking server — showing cached events"
			h.mu.Unlock()
			h.app.Invalidate()
			return
		}
		seen := make(map[string]bool)
		var merged []api.Hackathon
		for _, item := range res.Hackathons {
			k := strings.ToLower(strings.TrimSpace(item.Title))
			if !seen[k] {
				seen[k] = true
				merged = append(merged, item)
			}
		}
		for _, item := range data.StaticHackathons {
			k := strings.ToLower(strings.TrimSpace(item.Title))
			if !seen[k] {
				seen[k] = true
				merged = append(merged, item)
			}
		}
		h.mu.Lock()
		h.live = res.Live
		h.loading = false
		h.loadErr = ""
		h.hacks = merged
		h.syncedAt = res.SyncedAt
		h.mu.Unlock()
		h.app.store.SetCachedHackathons(merged)
		h.app.Invalidate()
	}()
}

func (h *HackathonsScreen) Layout(gtx layout.Context) layout.Dimensions {
	for i, r := range hackRegions {
		if h.regBtns[i].Clicked(gtx) {
			h.region = r
		}
	}
	if h.endedBtn.Clicked(gtx) {
		h.showEnded = !h.showEnded
	}
	if h.refreshBtn.Clicked(gtx) {
		h.LoadLive()
		h.app.Toast("Refreshing hackathons...")
	}

	h.mu.Lock()
	all := append([]api.Hackathon(nil), h.hacks...)
	isLive := h.live
	isLoading := h.loading
	loadErr := h.loadErr
	h.mu.Unlock()

	var filtered []api.Hackathon
	for _, item := range all {
		if h.region != "All" && item.Region != h.region {
			continue
		}
		_, _, expired, _ := data.HackathonStatus(item.DeadlineISO)
		if expired && !h.showEnded {
			continue
		}
		filtered = append(filtered, item)
	}

	if len(h.itemBtns) < len(filtered) {
		h.itemBtns = make([]widget.Clickable, len(filtered))
	}
	for i := range filtered {
		if h.itemBtns[i].Clicked(gtx) {
			openExternal(h.app, filtered[i].URL)
		}
	}

	th := h.app.th
	return th.List(gtx, &h.list, len(filtered)+1, func(gtx layout.Context, idx int) layout.Dimensions {
		if idx == 0 {
			return layout.Inset{Top: 14, Bottom: 8, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				sub := fmt.Sprintf("%d events", len(filtered))
				if isLoading {
					sub += " · Syncing live feed..."
				} else if loadErr != "" {
					sub += " · " + loadErr
				} else if isLive {
					sub += " · Live Devfolio/Unstop/Devpost feed"
				}
				endedLbl := "Show Ended"
				if h.showEnded {
					endedLbl = "Hide Ended"
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.H1(gtx, "Hackathons") }),
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Muted(gtx, sub) }),
					layout.Rigid(layout.Spacer{Height: 10}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SecondaryBtn(gtx, &h.refreshBtn, "Refresh") }),
							layout.Rigid(layout.Spacer{Width: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SecondaryBtn(gtx, &h.endedBtn, endedLbl) }),
						)
					}),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.FlowWrap(gtx, 6, 6, len(hackRegions), func(gtx layout.Context, i int) layout.Dimensions {
							return th.Chip(gtx, &h.regBtns[i], hackRegions[i], h.region == hackRegions[i])
						})
					}),
				)
			})
		}

		item := filtered[idx-1]
		lbl, urgent, expired, _ := data.HackathonStatus(item.DeadlineISO)
		bg, fg := th.P.BrandSoft, th.P.BrandText
		if urgent {
			bg, fg = th.P.WarnSoft, th.P.Warn
		} else if expired {
			bg, fg = th.P.Surface2, th.P.Faint
		}

		accent := th.P.Brand
		if urgent {
			accent = th.P.Warn
		} else if expired {
			accent = th.P.Faint
		}

		return layout.Inset{Top: 6, Bottom: 6, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return h.itemBtns[idx-1].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.AccentCard(gtx, 14, accent, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.Badge(gtx, lbl, bg, fg)
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Dimensions{}
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return th.Caption(gtx, item.Region)
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							l := material.Subtitle1(th.Mat, item.Title)
							l.Color = th.P.Text
							l.Font.Weight = font.SemiBold
							return l.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.Muted(gtx, fmt.Sprintf("%s · %s", item.Organizer, item.Location))
						}),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.Caption(gtx, item.DeadlineLabel)
						}),
					)
				})
			})
		})
	})
}
