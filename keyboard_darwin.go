// Copyright (C) 2026 Svenni Dal
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
package main

/*
#cgo LDFLAGS: -framework ApplicationServices

#include <ApplicationServices/ApplicationServices.h>

void keyDown(CGKeyCode key) {
    CGEventRef e = CGEventCreateKeyboardEvent(NULL, key, true);
    CGEventPost(kCGHIDEventTap, e);
    CFRelease(e);
}

void keyUp(CGKeyCode key) {
    CGEventRef e = CGEventCreateKeyboardEvent(NULL, key, false);
    CGEventPost(kCGHIDEventTap, e);
    CFRelease(e);
}
*/
import "C"

const (
	LeftCtrl           = 0x3B
	RightCtrl          = 0x3E
	LeftSquareBracket  = 0x21
	RightSquareBracket = 0x1E
)

func keyDown(code int) {
	C.keyDown(C.CGKeyCode(code))
}

func keyUp(code int) {
	C.keyUp(C.CGKeyCode(code))
}
