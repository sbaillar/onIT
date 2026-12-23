package busylight

import (
	"bytes"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// openPTY returns a pseudo-terminal: the master fd (the "device" side) and
// the path of the slave, which opens like a serial port. A master nobody
// reads is a board that has stopped draining its USB endpoint.
func openPTY(t *testing.T) (master int, slave string) {
	t.Helper()
	master, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pty available: %v", err)
	}
	t.Cleanup(func() { unix.Close(master) })
	var name [128]byte
	for _, c := range []struct {
		req uint
		arg uintptr
	}{
		{unix.TIOCPTYGRANT, 0},
		{unix.TIOCPTYUNLK, 0},
		{unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))},
	} {
		if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(master), uintptr(c.req), c.arg); e != 0 {
			t.Fatalf("pty ioctl %#x: %v", c.req, e)
		}
	}
	return master, unix.ByteSliceToString(name[:])
}

func within(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s still blocked after %v", what, d)
	}
}

func shortStall(t *testing.T) {
	old := serialWriteStall
	serialWriteStall = 200 * time.Millisecond
	t.Cleanup(func() { serialWriteStall = old })
}

// The bug this port type exists for: a blocking write(2) to a board that has
// stopped reading never returned, and it held the transport lock.
func TestSerialWriteToWedgedDeviceTimesOut(t *testing.T) {
	shortStall(t)
	_, slave := openPTY(t)
	port, err := openSerial(slave)
	if err != nil {
		t.Fatal(err)
	}
	within(t, 3*time.Second, "write", func() {
		n, err := port.Write(make([]byte, 256<<10))
		if err != errWriteStalled {
			t.Errorf("write = %d, %v; want errWriteStalled", n, err)
		}
	})
	// close must not wait for the unsent bytes to drain either
	within(t, 3*time.Second, "close", func() { port.Close() })
}

// One stall must cost the transport its port, not its lock.
func TestSerialTransportRecoversFromWedgedDevice(t *testing.T) {
	shortStall(t)
	_, slave := openPTY(t)
	port, err := openSerial(slave)
	if err != nil {
		t.Fatal(err)
	}
	tr := newSerialTransport(func(string) {})
	tr.port = port
	tr.conn.Store(true)
	go tr.reader(port)
	within(t, 3*time.Second, "sendLine", func() {
		if tr.sendLine("EMOJI:" + string(bytes.Repeat([]byte("A"), 64<<10))) {
			t.Error("sendLine to a wedged device = true, want false")
		}
	})
	within(t, time.Second, "close", tr.close)
	if tr.connected() {
		t.Error("still connected after a stalled write")
	}
}

// A device that reads slowly is not a wedged one: every byte arrives.
func TestSerialWriteSlowReader(t *testing.T) {
	master, slave := openPTY(t)
	port, err := openSerial(slave)
	if err != nil {
		t.Fatal(err)
	}
	defer port.Close()
	want := bytes.Repeat([]byte("0123456789abcde\n"), 2400) // ~38KB, one emoji
	got := make(chan []byte, 1)
	go func() {
		var b []byte
		buf := make([]byte, 512)
		for len(b) < len(want) {
			n, err := unix.Read(master, buf)
			if err != nil {
				break
			}
			b = append(b, buf[:n]...)
			time.Sleep(time.Millisecond)
		}
		got <- b
	}()
	if n, err := port.Write(want); err != nil || n != len(want) {
		t.Fatalf("write = %d, %v; want %d, nil", n, err, len(want))
	}
	select {
	case b := <-got:
		if !bytes.Equal(b, want) {
			t.Errorf("device received %d bytes that differ from the %d sent", len(b), len(want))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("device never received the whole payload")
	}
}

func TestSerialReadAndClose(t *testing.T) {
	master, slave := openPTY(t)
	port, err := openSerial(slave)
	if err != nil {
		t.Fatal(err)
	}
	unix.Write(master, []byte("VERSION:1\n"))
	buf := make([]byte, 64)
	within(t, 2*time.Second, "read", func() {
		if n, err := port.Read(buf); err != nil || string(buf[:n]) != "VERSION:1\n" {
			t.Errorf("read = %q, %v", buf[:n], err)
		}
	})
	// closing unblocks an idle reader
	errc := make(chan error, 1)
	go func() { _, err := port.Read(buf); errc <- err }()
	time.Sleep(50 * time.Millisecond)
	within(t, 2*time.Second, "close", func() { port.Close() })
	select {
	case err := <-errc:
		if err == nil {
			t.Errorf("read after close = %v, want an error", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reader still blocked after close")
	}
	if _, err := port.Write([]byte("x")); err == nil {
		t.Error("write after close = nil error")
	}
}
