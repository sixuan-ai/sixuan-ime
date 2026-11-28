package main

/*
#include "native.h"
*/
import "C"

var inputKeyHandler = handleKey

// The public engine receives keys from IBus, so setup needs no access to raw
// keyboard devices. evdev 监听可用时（见 desktop.c:scan_keys）IBus 只补充
// 控制键，普通键以 evdev 的真实设备状态为准。
//
//export goInputKey
func goInputKey(code, value C.int) C.int {
	if !publicBuild || app == nil || app.locked || !app.config.HoldCtrl {
		return 0
	}
	if value == 1 && app.phase != "idle" {
		// 有 evdev 通路时 Esc 取消由 handleKey 处理，避免同一次按键两条
		// 通路各取消一次；空格停止仍由引擎吞掉。
		if code == keyEscape && C.native_keyboards() == 0 {
			app.action("cancel")
			return 1
		}
		if code == keySpace && app.phase == "recording" {
			app.action("stop")
			return 1
		}
	}
	inputKeyHandler("ibus", int(code), int(value))
	return 0
}
