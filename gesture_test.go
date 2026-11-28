package main

import (
	"testing"
	"time"
)

func makeGesture() gesture { g := gesture{hold: time.Millisecond}; g.reset(); return g }
func TestHoldReleaseAndStop(t *testing.T) {
	g := makeGesture()
	g.feed("k", 29, 1, "idle")
	g.candidate.start = time.Now().Add(-time.Second)
	if g.check("idle") != "start" {
		t.Fatal("hold did not fire")
	}
	if g.feed("k", 29, 0, "recording") != "" {
		t.Fatal("first release stopped")
	}
	g.feed("k", 97, 1, "recording")
	if g.feed("k", 97, 0, "recording") != "stop" {
		t.Fatal("second tap did not stop")
	}
}
func TestChordsAndRepeats(t *testing.T) {
	g := makeGesture()
	g.feed("k", 29, 1, "idle")
	g.feed("k", 46, 1, "idle")
	g.candidate.start = time.Now().Add(-time.Second)
	if g.check("idle") != "" {
		t.Fatal("chord activated")
	}
	g.reset()
	g.feed("k", 29, 1, "idle")
	g.candidate.fired = true
	if g.feed("k", 46, 1, "recording") != "cancel" {
		t.Fatal("late chord not canceled")
	}
	if g.feed("k", 29, 2, "recording") != "" {
		t.Fatal("repeat")
	}
}
func TestDevicesAndBusy(t *testing.T) {
	g := makeGesture()
	g.feed("a", 42, 3, "idle")
	g.feed("b", 29, 1, "idle")
	if g.candidate != nil {
		t.Fatal("held modifier ignored")
	}
	g.reset()
	g.feed("k", 29, 1, "transcribing")
	if g.candidate != nil {
		t.Fatal("busy activation")
	}
	g.feed("k", -1, 0, "idle")
	if len(g.down) != 0 {
		t.Fatal("reset")
	}
}

// 掉键校准：设备丢了抬起事件时 down 会残留，alone 判断永不成立、快捷键彻底
// 失效。周期重建（-2 清该设备 + 补回真实按住的键）必须清掉残留、不误伤其它
// 设备、不丢弃正在进行的候选。
func TestReconcileClearsStuckKey(t *testing.T) {
	g := makeGesture()
	g.feed("kb1", keyRightCtrl, 1, "idle")
	g.feed("kb1", 46, 1, "idle") // 模拟抬起事件丢失
	g.feed("kb2", 42, 3, "idle") // 另一设备上真实按住的键
	if len(g.down) != 3 {
		t.Fatalf("前置状态不符: %v", g.down)
	}
	g.feed("kb1", -2, 0, "idle")
	g.feed("kb1", keyRightCtrl, 3, "idle")
	if _, ok := g.down[keyID{"kb1", 46}]; ok {
		t.Fatal("残留键未清掉")
	}
	if !g.down[keyID{"kb1", keyRightCtrl}] || !g.down[keyID{"kb2", 42}] {
		t.Fatalf("真实按住的键被误清: %v", g.down)
	}
	if g.candidate == nil {
		t.Fatal("校准丢弃了进行中的候选")
	}
}

// 引擎持有焦点时同一物理按键会从 evdev 和 IBus 各来一次：按下要去重、抬起
// 来自任一路都要能结束候选，且不能留下残压。
func TestDualPathDuplicateKey(t *testing.T) {
	g := makeGesture()
	g.feed("/dev/input/event5", keyLeftCtrl, 1, "idle")
	g.feed("ibus", keyLeftCtrl, 1, "idle")
	if len(g.down) != 1 {
		t.Fatalf("重复上报未去重: %v", g.down)
	}
	if g.candidate == nil || g.candidate.chord {
		t.Fatal("重复上报破坏了候选")
	}
	g.candidate.start = time.Now().Add(-time.Second)
	if g.check("idle") != "start" {
		t.Fatal("去重后应能触发")
	}
	if r := g.feed("ibus", keyLeftCtrl, 0, "recording"); r != "" {
		t.Fatalf("首次松手不应停止: %q", r)
	}
	if len(g.down) != 0 {
		t.Fatalf("按下态未清空: %v", g.down)
	}
	g.feed("/dev/input/event5", keyLeftCtrl, 1, "recording")
	g.feed("ibus", keyLeftCtrl, 1, "recording")
	if g.candidate == nil || g.candidate.chord {
		t.Fatal("录音中再按被去重破坏")
	}
	if r := g.feed("/dev/input/event5", keyLeftCtrl, 0, "recording"); r != "stop" {
		t.Fatalf("再点按应停止: %q", r)
	}
	if len(g.down) != 0 {
		t.Fatalf("停止后仍有残留: %v", g.down)
	}
}

func TestKeyboardWarning(t *testing.T) {
	if keyboardWarning(0) == "" {
		t.Fatal("0 设备应给出提示")
	}
	if keyboardWarning(2) != "" {
		t.Fatal("有设备时不应提示")
	}
}
