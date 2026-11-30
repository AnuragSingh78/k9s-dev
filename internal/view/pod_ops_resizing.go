// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
)

const (
	defaultSidebarWidth = 22
	defaultPodRowWeight = 7
	defaultBottomWeight = 6
)

// initDockControls adds mouse-clickable controls rather than requiring users
// to remember a resizing chord. All initial sizes match the existing cockpit.
func (o *podOpsDock) initDockControls() {
	o.sidebarWidth = defaultSidebarWidth
	o.podsWeight = defaultPodRowWeight
	o.paneWeights = [3]int{3, 4, 3}
	o.toolbar = tview.NewFlex().SetDirection(tview.FlexColumn)
	o.toolbar.SetBackgroundColor(o.app.Styles.BgColor())

	// Buttons are compact to fit inside the area to the right of the sidebar.
	// Event copy comes first so it remains visible on narrower terminals.
	type action struct {
		label string
		width int
		run func()
	}
	buttons := []action{
		{"COPY EVENT", 13, func() { o.copyEvent(false) }},
		{"COPY ALL", 11, func() { o.copyEvent(true) }},
		{"NAV-", 7, func() { o.resizeSidebar(-2) }},
		{"NAV+", 7, func() { o.resizeSidebar(2) }},
		{"POD-", 7, func() { o.resizePods(-1) }},
		{"POD+", 7, func() { o.resizePods(1) }},
		{"DOC-", 7, func() { o.resizePane(0, -1) }},
		{"DOC+", 7, func() { o.resizePane(0, 1) }},
		{"LOG-", 7, func() { o.resizePane(1, -1) }},
		{"LOG+", 7, func() { o.resizePane(1, 1) }},
		{"EVT-", 7, func() { o.resizePane(2, -1) }},
		{"EVT+", 7, func() { o.resizePane(2, 1) }},
		{"RESET", 9, o.resetPaneSizes},
	}
	for _, act := range buttons {
		action := act
		button := tview.NewButton(action.label).
			SetLabelColor(tcell.NewHexColor(0xbaffcc)).
			SetLabelColorActivated(tcell.NewHexColor(0x020804)).
			SetBackgroundColorActivated(tcell.NewHexColor(0xff375e))
		button.SetBackgroundColor(tcell.NewHexColor(0x0b3018))
		button.SetSelectedFunc(func() {
			action.run()
			// Clicking a toolbar button should not trap subsequent Tab keys.
			if o.visible {
				panes := o.focusables()
				if o.activePane >= 0 && o.activePane < len(panes) &&
					panes[o.activePane] != nil {
					o.app.SetFocus(panes[o.activePane])
					o.highlightPane(o.activePane)
				}
			}
		})
		o.toolbar.AddItem(button, action.width, 0, false)
	}
	o.toolbar.AddItem(tview.NewTextView().SetText("  SIZE -/+  RESET").SetTextColor(tcell.NewHexColor(0x79ffa2)), 0, 1, false)

	o.dockArea = tview.NewFlex().SetDirection(tview.FlexRow)
	o.dockArea.AddItem(o.toolbar, 1, 0, false)
	o.dockArea.AddItem(o.dock, 0, 1, false)
	o.bindMousePaneFocus()
}

// Mouse focus uses the same red border as Tab navigation. The original
// mouse event is returned so native scrolling and selection still work.
func (o *podOpsDock) bindMousePaneFocus() {
	hook := func(index int) func(tview.MouseAction, *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		return func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
			if action == tview.MouseLeftClick && o.visible {
				o.highlightPane(index)
			}
			return action, event
		}
	}
	o.nav.SetMouseCapture(hook(0))
	o.details.SetMouseCapture(hook(2))
	o.logTable.SetMouseCapture(hook(3))
	o.logs.SetMouseCapture(hook(3))
}

func (o *podOpsDock) resizeSidebar(delta int) {
	next := o.sidebarWidth + delta
	if next < 14 { next = 14 }
	if next > 38 { next = 38 }
	o.sidebarWidth = next
	if o.app.cockpitArea != nil {
		o.app.cockpitArea.ResizeItem(o.nav, next, 0)
	}
}

func (o *podOpsDock) resizePods(delta int) {
	next := o.podsWeight + delta
	if next < 3 { next = 3 }
	if next > 16 { next = 16 }
	o.podsWeight = next
	if o.app.cockpitRight != nil {
		o.app.cockpitRight.ResizeItem(o.app.Content, 0, next)
	}
}

// resizePane changes only the specified lower panel's relative width.
// Default proportions remain 3:4:3 for Doctor:Logs:Events.
func (o *podOpsDock) resizePane(index, delta int) {
	if index < 0 || index >= len(o.paneWeights) { return }
	next := o.paneWeights[index] + delta
	if next < 1 { next = 1 }
	if next > 12 { next = 12 }
	o.paneWeights[index] = next
	switch index {
	case 0: o.dock.ResizeItem(o.details, 0, next)
	case 1: o.dock.ResizeItem(o.logPanel, 0, next)
	case 2: o.dock.ResizeItem(o.events, 0, next)
	}
}

func (o *podOpsDock) resetPaneSizes() {
	o.sidebarWidth = defaultSidebarWidth
	o.podsWeight = defaultPodRowWeight
	o.dockWeight = defaultBottomWeight
	o.paneWeights = [3]int{3, 4, 3}
	if o.app.cockpitArea != nil {
		o.app.cockpitArea.ResizeItem(o.nav, o.sidebarWidth, 0)
	}
	if o.app.cockpitRight != nil {
		o.app.cockpitRight.ResizeItem(o.app.Content, 0, o.podsWeight)
		o.app.cockpitRight.ResizeItem(o.dockArea, 0, o.dockWeight)
	}
	o.dock.ResizeItem(o.details, 0, o.paneWeights[0])
	o.dock.ResizeItem(o.logPanel, 0, o.paneWeights[1])
	o.dock.ResizeItem(o.events, 0, o.paneWeights[2])
}
