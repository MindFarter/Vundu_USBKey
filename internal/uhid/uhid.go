// Package uhid makes a virtual USB passkey (a HID device with the FIDO usage page) through
// Linux's /dev/uhid. No kernel module and no root are needed once /dev/uhid is readable by
// your group (the install script adds a udev rule for that).
package uhid

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sync"
)

// Values measured from <linux/uhid.h> with sizeof/offsetof (see uhid_test.go).
const (
	eventSize = 4380

	evDestroy = 1
	evOutput  = 6
	evCreate2 = 11
	evInput2  = 12

	offName, offPhys, offUniq = 4, 132, 196
	offRdSize, offBus         = 260, 262
	offVendor, offProduct     = 264, 268
	offVersion, offCountry    = 272, 276
	offRdData                 = 280

	offOutSize, offOutData = 4100, 4
	offInSize, offInData   = 4, 6

	busUSB     = 3
	reportSize = 64
)

// FIDO usage page 0xF1D0, 64-byte input and output reports, no report ids.
var reportDescriptor = []byte{
	0x06, 0xD0, 0xF1, 0x09, 0x01, 0xA1, 0x01,
	0x09, 0x20, 0x15, 0x00, 0x26, 0xFF, 0x00, 0x75, 0x08, 0x95, 0x40, 0x81, 0x02,
	0x09, 0x21, 0x15, 0x00, 0x26, 0xFF, 0x00, 0x75, 0x08, 0x95, 0x40, 0x91, 0x02,
	0xC0,
}

type Device struct {
	f    *os.File
	mu   sync.Mutex
	done chan struct{}
}

// Create makes the device. onReport gets every 64-byte report the computer sends.
// It is called one at a time, in order.
func Create(name string, vendor, product uint32, onReport func([]byte)) (*Device, error) {
	f, err := os.OpenFile("/dev/uhid", os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("cannot open /dev/uhid (run scripts/install.sh once): %w", err)
	}
	ev := make([]byte, eventSize)
	binary.LittleEndian.PutUint32(ev, evCreate2)
	copy(ev[offName:offPhys], name)
	copy(ev[offPhys:offUniq], "vundu-usbkey")
	binary.LittleEndian.PutUint16(ev[offRdSize:], uint16(len(reportDescriptor)))
	binary.LittleEndian.PutUint16(ev[offBus:], busUSB)
	binary.LittleEndian.PutUint32(ev[offVendor:], vendor)
	binary.LittleEndian.PutUint32(ev[offProduct:], product)
	binary.LittleEndian.PutUint32(ev[offVersion:], 1)
	copy(ev[offRdData:], reportDescriptor)
	if _, err := f.Write(ev); err != nil {
		f.Close()
		return nil, fmt.Errorf("cannot create virtual device: %w", err)
	}
	d := &Device{f: f, done: make(chan struct{})}
	reports := make(chan []byte, 256)
	go func() { // one worker keeps reports in order even while a sign-in window is open
		for r := range reports {
			onReport(r)
		}
	}()
	go func() {
		defer close(d.done)
		defer close(reports)
		buf := make([]byte, eventSize)
		for {
			n, err := f.Read(buf)
			if err != nil || n < 4 {
				return
			}
			if binary.LittleEndian.Uint32(buf) != evOutput {
				continue
			}
			size := int(binary.LittleEndian.Uint16(buf[offOutSize:]))
			if size > 4096 {
				continue
			}
			if r := ReportFrom(buf[offOutData : offOutData+size]); r != nil {
				reports <- r
			}
		}
	}()
	return d, nil
}

// ReportFrom turns what the kernel hands over into a 64-byte report. Browsers write 65 bytes
// (a zero report id first); some paths give 64.
func ReportFrom(data []byte) []byte {
	if len(data) == reportSize+1 && data[0] == 0 {
		data = data[1:]
	}
	if len(data) != reportSize {
		return nil
	}
	return append([]byte(nil), data...)
}

// Send gives one 64-byte report to the computer.
func (d *Device) Send(report []byte) error {
	if len(report) != reportSize {
		return errors.New("report must be 64 bytes")
	}
	ev := make([]byte, eventSize)
	binary.LittleEndian.PutUint32(ev, evInput2)
	binary.LittleEndian.PutUint16(ev[offInSize:], reportSize)
	copy(ev[offInData:], report)
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.f.Write(ev)
	return err
}

// Done closes when the device is gone.
func (d *Device) Done() <-chan struct{} { return d.done }

// Close removes the virtual key from the computer.
func (d *Device) Close() {
	ev := make([]byte, eventSize)
	binary.LittleEndian.PutUint32(ev, evDestroy)
	d.mu.Lock()
	d.f.Write(ev)
	d.mu.Unlock()
	d.f.Close()
}
