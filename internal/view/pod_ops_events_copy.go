// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	v1 "k8s.io/api/core/v1"
)

const maxDockEvents = 20

// podEventCopyText retains the complete Kubernetes event message, including
// the part that wraps beyond the visible terminal cell.
func podEventCopyText(ev v1.Event) string {
	return fmt.Sprintf("%s  %s  %s\n%s",
		ev.Type, ev.Reason, eventTimestamp(ev).Local().Format("2006-01-02 15:04:05"),
		strings.TrimSpace(ev.Message))
}

func renderCopyablePodEvents(events []v1.Event) string {
	if len(events) == 0 {
		return " No recent pod events found."
	}
	var out strings.Builder
	for i, ev := range events {
		if i >= maxDockEvents {
			break
		}
		color := "#baffcc"
		if ev.Type == v1.EventTypeWarning {
			color = "#ffca58"
		}
		// The event's entire wrapped region is mouse selectable.
		fmt.Fprintf(&out, "[\"evt%d\"] [%s::b]%s[-:-:-]  %s  %s\n %s[\"\"]\n\n",
			i, color, tview.Escape(ev.Type), tview.Escape(ev.Reason),
			eventTimestamp(ev).Local().Format("15:04:05"),
			tview.Escape(strings.TrimSpace(ev.Message)))
	}
	return out.String()
}

func (o *podOpsDock) initEventCopy() {
	o.events.SetRegions(true)
	o.events.SetHighlightedFunc(func(added, _, _ []string) {
		for _, id := range added {
			if !strings.HasPrefix(id, "evt") {
				continue
			}
			index, err := strconv.Atoi(strings.TrimPrefix(id, "evt"))
			if err == nil && index >= 0 && index < len(o.eventItems) {
				o.selectedEvent = index
				return
			}
		}
	})
	o.events.SetInputCapture(func(evt *tcell.EventKey) *tcell.EventKey {
		if o.handleEventKey(evt) {
			return nil
		}
		return evt
	})
	// Clicking the text also makes the active border red; the native TextView
	// mouse handler selects the clicked region without needing a custom widget.
	o.events.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		if action == tview.MouseLeftClick && o.visible {
			o.highlightPane(4)
		}
		return action, event
	})
}

func (o *podOpsDock) setEventEntries(events []v1.Event, listErr error) {
	o.eventItems = nil
	o.selectedEvent = 0
	if listErr != nil {
		o.events.SetText("[#ffca58::b]Events unavailable[-:-:-]\n" + tview.Escape(listErr.Error()))
		return
	}
	n := len(events)
	if n > maxDockEvents {
		n = maxDockEvents
	}
	o.eventItems = append(o.eventItems, events[:n]...)
	o.events.SetText(renderCopyablePodEvents(o.eventItems))
	if n > 0 {
		o.events.Highlight("evt0")
	}
}

func (o *podOpsDock) selectEvent(delta int) {
	if len(o.eventItems) == 0 {
		return
	}
	next := o.selectedEvent + delta
	if next < 0 {
		next = 0
	}
	if next >= len(o.eventItems) {
		next = len(o.eventItems) - 1
	}
	o.selectedEvent = next
	o.events.Highlight(fmt.Sprintf("evt%d", next))
	o.events.ScrollToHighlight()
}

func (o *podOpsDock) eventClipboardText(all bool) string {
	if len(o.eventItems) == 0 {
		return ""
	}
	if !all {
		index := o.selectedEvent
		if index < 0 || index >= len(o.eventItems) {
			index = 0
		}
		return podEventCopyText(o.eventItems[index])
	}
	records := make([]string, 0, len(o.eventItems))
	for _, event := range o.eventItems {
		records = append(records, podEventCopyText(event))
	}
	return strings.Join(records, "\n\n")
}

func (o *podOpsDock) copyEvent(all bool) {
	value := o.eventClipboardText(all)
	if value == "" {
		o.app.Flash().Warn("No selected pod events to copy")
		return
	}
	if err := clipboardWrite(value); err != nil {
		o.app.Flash().Err(err)
		return
	}
	if all {
		o.app.Flash().Info("Copied all visible pod events to clipboard")
	} else {
		o.app.Flash().Info("Copied selected pod event to clipboard")
	}
}

// handleEventKey is also invoked at the application capture level so the
// existing global Enter action cannot take priority over an event-pane copy.
func (o *podOpsDock) handleEventKey(evt *tcell.EventKey) bool {
	if !o.visible || o.app.InCmdMode() || o.app.GetFocus() != o.events {
		return false
	}
	switch evt.Key() {
	case tcell.KeyEnter:
		o.copyEvent(false)
		return true
	case tcell.KeyRune:
		switch evt.Rune() {
		case 'c':
			o.copyEvent(false)
			return true
		case 'C':
			o.copyEvent(true)
			return true
		case 'j':
			o.selectEvent(1)
			return true
		case 'k':
			o.selectEvent(-1)
			return true
		}
	}
	return false
}
