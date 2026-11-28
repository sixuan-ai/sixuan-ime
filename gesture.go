package main

import "time"

type keyID struct {
	device string
	code   int
}
type candidate struct {
	key          keyID
	start        time.Time
	phase        string
	fired, chord bool
}
type gesture struct {
	down      map[keyID]bool
	candidate *candidate
	hold      time.Duration
}

func (g *gesture) reset() { g.down = map[keyID]bool{}; g.candidate = nil }

// Linux evdev 键码（IBus 侧 desktop.c:native_public_key 翻译成同一套数字）。
const (
	keyLeftCtrl  = 29
	keyRightCtrl = 97
	keyLeftAlt   = 56
	keyRightAlt  = 100
	keyEscape    = 1
	keySpace     = 57
)

// controlKeyCode 标记 evdev 与 IBus 两条通路都会上报的控制键（修饰键、Esc、
// 空格）。引擎持有焦点时同一个物理按键会从两条通路各来一次：按下按“同键码
// 已按下”去重，抬起连同所有设备的同键码一起清除，否则 down 里留两个 keyID，
// alone 判断失败、快捷键反而失灵。
func controlKeyCode(code int) bool {
	switch code {
	case keyLeftCtrl, keyRightCtrl, keyLeftAlt, keyRightAlt, keyEscape, keySpace:
		return true
	}
	return false
}

func (g *gesture) feed(device string, code, value int, phase string) string {
	if code == -2 {
		// 设备按下态被重建（周期校准）：只清该设备的残留，候选保留——
		// 随后同一批 value=3 会把真实按住的键补回 down。
		for k := range g.down {
			if k.device == device {
				delete(g.down, k)
			}
		}
		return ""
	}
	if code < 0 {
		g.reset()
		return ""
	}
	if value == 2 {
		return ""
	}
	k := keyID{device, code}
	if value == 3 {
		g.down[k] = true
		return ""
	}
	if value == 1 {
		if g.down[k] {
			return ""
		}
		if controlKeyCode(code) {
			for d := range g.down {
				if d.code == code {
					return "" // 同一物理键被另一条通路重复上报
				}
			}
		}
		alone := len(g.down) == 0
		g.down[k] = true
		if (code == keyLeftCtrl || code == keyRightCtrl) && alone && (phase == "idle" || phase == "recording") {
			g.candidate = &candidate{key: k, start: time.Now(), phase: phase}
		} else if c := g.candidate; c != nil {
			c.chord = true
			if c.fired && c.phase == "idle" && phase == "recording" {
				return "cancel"
			}
		}
	} else if value == 0 {
		delete(g.down, k)
		if controlKeyCode(code) {
			for d := range g.down { // 另一条通路的同键码按下态一并清除
				if d.code == code {
					delete(g.down, d)
				}
			}
		}
		// 候选按“键码”匹配：抬起可能来自另一条通路（device 不同）。
		if c := g.candidate; c != nil && c.key.code == code {
			g.candidate = nil
			if c.phase == "recording" && !c.chord && phase == "recording" {
				return "stop"
			}
		}
	}
	return ""
}
func (g *gesture) check(phase string) string {
	c := g.candidate
	if c != nil && c.phase == "idle" && !c.chord && !c.fired && phase == "idle" && len(g.down) == 1 && g.down[c.key] && time.Since(c.start) >= g.hold {
		c.fired = true
		return "start"
	}
	return ""
}
