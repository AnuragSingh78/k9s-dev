// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"
	"time"

	"github.com/derailed/k9s/internal/config/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestPodEventCopyPreservesCompletePullingMessage(t *testing.T) {
	ev := v1.Event{
		Type: v1.EventTypeNormal,
		Reason: "Pulling",
		Message: `Pulling image "dockerhub.gemalto.com/iot-tac/tac-cards:3.9.0-beta.1-build.957" with extra diagnostic context`,
		LastTimestamp: metav1.NewTime(time.Date(2026, time.November, 30, 14, 56, 13, 0, time.Local)),
	}
	text := podEventCopyText(ev)
	assert.Contains(t, text, "Normal  Pulling")
	assert.Contains(t, text, ev.Message)
	assert.Contains(t, text, "14:56:13")
	assert.NotContains(t, text, "…")

	app := NewApp(mock.NewMockConfig(t))
	o := newPodOpsDock(app)
	o.setEventEntries([]v1.Event{ev}, nil)
	assert.Equal(t, text, o.eventClipboardText(false))
	assert.Contains(t, o.events.GetText(false), "evt0")
}

func TestPodEventSelectionAndAllCopy(t *testing.T) {
	app := NewApp(mock.NewMockConfig(t))
	o := newPodOpsDock(app)
	evs := []v1.Event{
		{Type: v1.EventTypeWarning, Reason: "BackOff", Message: "retrying image download"},
		{Type: v1.EventTypeNormal, Reason: "Pulled", Message: "Image is already present"},
	}
	o.setEventEntries(evs, nil)
	require.Len(t, o.eventItems, 2)
	o.selectEvent(1)
	assert.Equal(t, 1, o.selectedEvent)
	assert.Contains(t, o.eventClipboardText(false), "Image is already present")
	all := o.eventClipboardText(true)
	assert.Contains(t, all, "retrying image download")
	assert.Contains(t, all, "Image is already present")
	o.selectEvent(10)
	assert.Equal(t, 1, o.selectedEvent)
	o.selectEvent(-10)
	assert.Equal(t, 0, o.selectedEvent)
	o.setEventEntries(nil, nil)
	assert.Equal(t, "", o.eventClipboardText(false))
}

func TestPodEventRenderingEscapesApplicationText(t *testing.T) {
	events := []v1.Event{{Type: v1.EventTypeNormal, Reason: "Pulling", Message: "[red::b]untrusted[-::]"}}
	rendered := renderCopyablePodEvents(events)
	assert.True(t, strings.Contains(rendered, "[\"evt0\"]"))
	assert.Contains(t, rendered, "untrusted")
	assert.NotContains(t, rendered, "[red::b]untrusted")
}

func TestEmeraldPanelSizingRetainsDefaultsAndResets(t *testing.T) {
	app := NewApp(mock.NewMockConfig(t))
	o := newPodOpsDock(app)
	require.NotNil(t, o.toolbar)
	require.NotNil(t, o.dockArea)
	assert.Equal(t, 22, o.sidebarWidth)
	assert.Equal(t, 7, o.podsWeight)
	assert.Equal(t, 6, o.dockWeight)
	assert.Equal(t, [3]int{3, 4, 3}, o.paneWeights)

	o.resizeSidebar(-2)
	o.resizePods(-1)
	o.resizePane(0, -1)
	o.resizePane(1, 2)
	o.resizePane(2, -1)
	assert.Equal(t, 20, o.sidebarWidth)
	assert.Equal(t, 6, o.podsWeight)
	assert.Equal(t, [3]int{2, 6, 2}, o.paneWeights)

	for n := 0; n < 40; n++ {
		o.resizePane(2, -1)
		o.resizeSidebar(-2)
	}
	assert.Equal(t, 1, o.paneWeights[2])
	assert.Equal(t, 14, o.sidebarWidth)

	o.resetPaneSizes()
	assert.Equal(t, 22, o.sidebarWidth)
	assert.Equal(t, 7, o.podsWeight)
	assert.Equal(t, 6, o.dockWeight)
	assert.Equal(t, [3]int{3, 4, 3}, o.paneWeights)
}
