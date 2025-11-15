package main

import (
	"fmt"

	"gitlab.com/gomidi/midi/v2"
	_ "gitlab.com/gomidi/midi/v2/drivers/rtmididrv" // autoregisters driver
)

const midiIn = "Launchkey Mini MK4 25 MIDI Out"
const midiOut = "M4"

func update(midiQueue []midi.Message) []midi.Message {
	updatedQueue := []midi.Message{}

	for _, message := range midiQueue {
		if message.Is(midi.TimingClockMsg) {
			continue
		}

		updatedQueue = append(updatedQueue, message)
	}

	return updatedQueue
}

func main() {
	defer midi.CloseDriver()

	// initialize input
	fmt.Println("in ports: \n" + midi.GetInPorts().String())
	in, err := midi.FindInPort(midiIn)
	if err != nil {
		fmt.Println("can't find in port")
		return
	}

	midiInBuffer := []midi.Message{}
	_, err = midi.ListenTo(in, func(message midi.Message, timestampms int32) {
		midiInBuffer = append(midiInBuffer, message)
	}, midi.UseSysEx())

	if err != nil {
		fmt.Printf("Error reading MIDI: %s\n", err)
		return
	}

	// initialize output
	fmt.Println("out ports: \n" + midi.GetOutPorts().String())
	out, err := midi.FindOutPort(midiOut)
	if err != nil {
		fmt.Println("can't find out port")
		return
	}
	send, _ := midi.SendTo(out)

	// run update
	for {
		// populate the MIDI queue with the MIDI input buffer
		midiQueue := []midi.Message{}
		for len(midiInBuffer) > 0 {
			midiQueue = append(midiQueue, midiInBuffer[0])
			midiInBuffer = midiInBuffer[1:]
		}

		midiQueue = update(midiQueue)

		for _, message := range midiQueue {
			// TODO: add a cleanup step before sending messages
			// we don't want to be sending conflicting/pointless MIDI messages
			// TODO: should MIDI output be a module?
			err = send(message)
			if err != nil {
				fmt.Println(err)
				return
			}
		}
	}
}
