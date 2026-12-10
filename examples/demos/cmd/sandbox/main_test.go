package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func pressKey(m *model, ch rune, text string) {
	_, _ = m.Update(tea.KeyPressMsg{Code: ch, Text: text})
}

func TestPausedSpawnRefreshesRenderedBodies(t *testing.T) {
	m, err := newModel()
	if err != nil {
		t.Fatalf("newModel: %v", err)
	}
	defer m.closeWorld()

	// Pause simulation.
	pressKey(m, 'a', "a")
	if !m.paused {
		t.Fatalf("expected model to be paused")
	}
	stepBefore := m.stepCount
	timeBefore := m.simTime
	countBefore := len(m.items)

	// Spawn one box and an 8-body rain burst while paused.
	pressKey(m, 'b', "b")
	pressKey(m, 'r', "r")

	if m.stepCount != stepBefore || m.simTime != timeBefore {
		t.Fatalf("paused spawn advanced simulation: step %d->%d, time %f->%f", stepBefore, m.stepCount, timeBefore, m.simTime)
	}
	if len(m.items) != countBefore+9 {
		t.Fatalf("expected %d items after paused spawns, got %d", countBefore+9, len(m.items))
	}
	if len(m.xfBuf) != 1+len(m.items) {
		t.Fatalf("xfBuf not refreshed on paused spawn: len(xfBuf)=%d, want %d", len(m.xfBuf), 1+len(m.items))
	}

	frame := m.renderScene()
	if !strings.Contains(frame, paletteANSI[kindKinematic]) {
		t.Fatalf("expected kinematic paddle to remain rendered after paused spawn")
	}
	if !strings.Contains(frame, paletteANSI[kindBox]) {
		t.Fatalf("expected dynamic boxes to remain rendered after paused spawn")
	}
}

func TestMultiSceneSimulationAndInteractions(t *testing.T) {
	m, err := newModel()
	if err != nil {
		t.Fatalf("newModel: %v", err)
	}
	defer m.closeWorld()

	// Scene 1: Explode blast + cycle all World.Draw debug overlay modes.
	pressKey(m, ' ', " ")
	for range int(debugOverlayCount) {
		pressKey(m, 'd', "d")
		view := m.View()
		if !strings.Contains(view.Content, "box3d-go") {
			t.Fatalf("missing header in Scene 1 view")
		}
	}

	// Scene 2: Articulated Joints & Breakable Mechanisms Lab.
	pressKey(m, '2', "2")
	if m.scene != sceneJointsLab {
		t.Fatalf("expected sceneJointsLab, got %v", m.scene)
	}
	if m.counters.JointCount < 10 {
		t.Fatalf("expected >= 10 joints in Joints Lab, got %d", m.counters.JointCount)
	}
	pressKey(m, 'm', "m")
	// Drop heavy anvil onto suspension bridge and step until center ForceThreshold pin snaps!
	pressKey(m, ' ', " ")
	for range 90 {
		_, _ = m.Update(tickMsg(time.Now()))
		if m.bridgeSnapped {
			break
		}
	}
	if !m.bridgeSnapped {
		t.Fatalf("expected heavy anvil drop to snap bridge center ForceThreshold pin via World.JointEvents")
	}
	if frame := m.renderScene(); !strings.Contains(frame, "\x1b[38;2;") {
		t.Fatalf("expected colored Braille output in Scene 2")
	}

	// Scene 3: Off-Road Rover (WheelJoint + HeightField + serialized Compound).
	pressKey(m, '3', "3")
	if m.scene != sceneOffRoadRover {
		t.Fatalf("expected sceneOffRoadRover, got %v", m.scene)
	}
	if m.counters.JointCount != 2 {
		t.Fatalf("expected 2 WheelJoints in Rover scene, got %d", m.counters.JointCount)
	}
	startPos, err := m.roverChassis.Position()
	if err != nil {
		t.Fatalf("roverChassis.Position: %v", err)
	}
	for range 45 {
		_, _ = m.Update(tickMsg(time.Now()))
	}
	endPos, err := m.roverChassis.Position()
	if err != nil {
		t.Fatalf("roverChassis.Position after drive: %v", err)
	}
	if endPos.X <= startPos.X+0.25 {
		t.Fatalf("expected motorized WheelJoints to drive rover forward: startX=%v endX=%v", startPos.X, endPos.X)
	}
	pressKey(m, 'r', "r")
	pressKey(m, ' ', " ")
	pressKey(m, 'j', "j")
	if frame := m.renderScene(); !strings.Contains(frame, "\x1b[38;2;") {
		t.Fatalf("expected colored Braille output in Scene 3")
	}

	// Scene 4: Character Mover Arena (CastMover + CollideMover + SolvePlanes + ClipVector).
	pressKey(m, '4', "4")
	if m.scene != sceneMoverArena {
		t.Fatalf("expected sceneMoverArena, got %v", m.scene)
	}
	moverStart := m.moverPos
	for range 40 {
		_, _ = m.Update(tickMsg(time.Now()))
	}
	if m.moverPos.X <= moverStart.X+0.5 {
		t.Fatalf("expected character mover to advance right across arena: start=%+v end=%+v", moverStart, m.moverPos)
	}
	pressKey(m, ' ', " ")
	_, _ = m.Update(tickMsg(time.Now()))
	if frame := m.renderScene(); !strings.Contains(frame, "\x1b[38;2;") {
		t.Fatalf("expected colored Braille output in Scene 4")
	}
}

func TestLiveRecordingAndRecPlayerScrubbing(t *testing.T) {
	m, err := newModel()
	if err != nil {
		t.Fatalf("newModel: %v", err)
	}
	defer m.closeWorld()

	// Record 16 frames on Scene 3 (exercises HeightField, Compound, WheelJoint, Hull, Sphere, and CastRayClosest).
	pressKey(m, '3', "3")
	pressKey(m, 'v', "v")
	if !m.recordingActive {
		t.Fatalf("expected recordingActive after pressing v")
	}
	for i := range 16 {
		if i == 5 {
			pressKey(m, ' ', " ")
		}
		_, _ = m.Update(tickMsg(time.Now()))
	}

	// Stop recording -> validates deterministic replay hash and opens RecPlayer at end frame.
	pressKey(m, 'v', "v")
	if m.recordingActive || !m.replayActive {
		t.Fatalf("expected replayActive=true after second v, got rec=%v replay=%v (%s)", m.recordingActive, m.replayActive, m.status)
	}
	if !m.replayValidated {
		t.Fatalf("expected ValidateReplay to pass deterministic state-hash check (%s)", m.status)
	}

	fc, err := m.player.FrameCount()
	if err != nil || fc != 16 {
		t.Fatalf("player.FrameCount = %d, %v, want 16", fc, err)
	}

	// Render replay frame (exercises replay World.Draw + DrawFrameQueries), scrub backward & forward.
	if view := m.View(); !strings.Contains(view.Content, "REPLAY") {
		t.Fatalf("expected REPLAY badge in view header")
	}
	pressKey(m, ',', ",")
	if f, _ := m.player.Frame(); f != 15 {
		t.Fatalf("expected frame 15 after ',', got %d", f)
	}
	pressKey(m, '0', "0")
	if f, _ := m.player.Frame(); f != 0 {
		t.Fatalf("expected frame 0 after '0', got %d", f)
	}
	pressKey(m, '.', ".")
	if f, _ := m.player.Frame(); f != 1 {
		t.Fatalf("expected frame 1 after '.', got %d", f)
	}

	// Exit RecPlayer back to live simulation.
	pressKey(m, 'v', "v")
	if m.replayActive {
		t.Fatalf("expected replayActive=false after third v")
	}
}
