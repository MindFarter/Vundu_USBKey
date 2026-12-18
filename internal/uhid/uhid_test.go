package uhid

import (
	"bytes"
	"os"
	"testing"
)

func TestReportFrom(t *testing.T) {
	r64 := bytes.Repeat([]byte{7}, 64)
	if got := ReportFrom(append([]byte{0}, r64...)); !bytes.Equal(got, r64) {
		t.Fatal("65-byte report (zero id first) not unwrapped")
	}
	if got := ReportFrom(r64); !bytes.Equal(got, r64) {
		t.Fatal("64-byte report changed")
	}
	if ReportFrom(r64[:10]) != nil || ReportFrom(append([]byte{1}, r64...)) != nil {
		t.Fatal("bad lengths must be dropped")
	}
}

func TestCreateAndDestroy(t *testing.T) {
	f, err := os.OpenFile("/dev/uhid", os.O_RDWR, 0)
	if err != nil {
		t.Skip("no access to /dev/uhid (install the udev rule): ", err)
	}
	f.Close()
	d, err := Create("Vundu USBKey test", 0x1209, 0x7A00, func([]byte) {})
	if err != nil {
		t.Fatal(err)
	}
	d.Close()
	<-d.Done()
}
