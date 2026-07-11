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

import (
	"fmt"
	"log"

	"gitlab.com/gomidi/midi/v2"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv"
)

func main() {
	ins := midi.GetInPorts()

	if len(ins) == 0 {
		log.Fatal("no MIDI inputs found")
	}

	fmt.Println("Available MIDI inputs:")

	for i, p := range ins {
		fmt.Printf("%d: %s\n", i, p)
	}

	in := ins[0]

	fmt.Printf("\nListening on: %s\n\n", in)

	stop, err := midi.ListenTo(in, func(msg midi.Message, timestampms int32) {
		var ch, key, vel uint8

		switch {
		case msg.GetNoteOn(&ch, &key, &vel):
			fmt.Printf("ON  note=%d vel=%d\n", key, vel)

			if vel == 0 {
				fmt.Printf("OFF note=%d\n", key)
				switch key {
				case 1:
					//keyUp(LeftCtrl)
					keyUp(LeftSquareBracket)
				case 2:
					//keyUp(RightCtrl)
					keyUp(RightSquareBracket)
				}
			} else {
				switch key {
				case 1:
					//keyDown(LeftCtrl)
					keyDown(LeftSquareBracket)
				case 2:
					//keyDown(RightCtrl)
					keyDown(RightSquareBracket)
				}
			}

		case msg.GetNoteOff(&ch, &key, &vel):
			fmt.Printf("OFF note=%d\n", key)
			switch key {
			case 1:
				//keyUp(LeftCtrl)
				keyUp(LeftSquareBracket)
			case 2:
				//keyUp(RightCtrl)
				keyUp(RightSquareBracket)
			}
		}
	})

	if err != nil {
		log.Fatal(err)
	}

	defer stop()

	select {}
}
