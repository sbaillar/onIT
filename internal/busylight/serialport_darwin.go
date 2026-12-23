package busylight

import (
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"go.bug.st/serial/unixutils"
	"golang.org/x/sys/unix"
)

// ttyPort is a serial port that stays O_NONBLOCK for its whole life.
// go.bug.st/serial opens with O_NONBLOCK but clears it again, so its Write is
// a bare blocking write(2): a board that stops draining USB parks the caller
// in the kernel for good, holding the transport lock. Non-blocking also makes
// close(2) discard unsent bytes instead of waiting for them to drain.
type ttyPort struct {
	fd     int
	wake   *unixutils.Pipe // written once by Close to interrupt Read
	closed atomic.Bool
	mu     sync.RWMutex // held shared during I/O, so Close can't free fd under it
}

func openSerial(name string) (io.ReadWriteCloser, error) {
	fd, err := unix.Open(name, unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	if err := setupTTY(fd); err != nil {
		unix.Close(fd)
		return nil, &os.PathError{Op: "configure", Path: name, Err: err}
	}
	wake, err := unixutils.NewPipe()
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	return &ttyPort{fd: fd, wake: wake}, nil
}

// setupTTY claims the port exclusively and puts it in raw 8N1 at baud.
func setupTTY(fd int) error {
	if err := unix.IoctlSetInt(fd, unix.TIOCEXCL, 0); err != nil {
		return err
	}
	tio, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	if err != nil {
		return err
	}
	tio.Iflag = 0
	tio.Oflag = 0
	tio.Lflag = 0
	tio.Cflag &^= unix.CSIZE | unix.PARENB | unix.PARODD | unix.CSTOPB | unix.CRTSCTS
	tio.Cflag |= unix.CS8 | unix.CREAD | unix.CLOCAL
	tio.Cc[unix.VMIN] = 1
	tio.Cc[unix.VTIME] = 0
	tio.Ispeed = baud
	tio.Ospeed = baud
	return unix.IoctlSetTermios(fd, unix.TIOCSETA, tio)
}

// Read blocks until data arrives, the device goes away, or Close is called.
func (p *ttyPort) Read(b []byte) (int, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for {
		if p.closed.Load() {
			return 0, os.ErrClosed
		}
		fds := unixutils.NewFDSet(p.fd, p.wake.ReadFD())
		if _, err := unixutils.Select(fds, nil, nil, -1); err == unix.EINTR {
			continue
		} else if err != nil {
			return 0, err
		}
		if p.closed.Load() {
			return 0, os.ErrClosed
		}
		n, err := unix.Read(p.fd, b)
		switch {
		case err == unix.EAGAIN || err == unix.EINTR:
			continue
		case err != nil:
			return 0, err
		case n == 0:
			return 0, io.EOF // unplugged
		}
		return n, nil
	}
}

// Write sends all of b, or fails with errWriteStalled once the device has
// accepted nothing for serialWriteStall.
func (p *ttyPort) Write(b []byte) (int, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	sent := 0
	progress := time.Now()
	for sent < len(b) {
		if p.closed.Load() {
			return sent, os.ErrClosed
		}
		n, err := unix.Write(p.fd, b[sent:])
		if n > 0 {
			sent += n
			progress = time.Now()
			continue
		}
		if err != nil && err != unix.EAGAIN && err != unix.EINTR {
			return sent, err
		}
		if time.Since(progress) > serialWriteStall {
			return sent, errWriteStalled
		}
		time.Sleep(2 * time.Millisecond) // output queue full; let it drain
	}
	return sent, nil
}

// Close interrupts any I/O in progress, then releases the port.
func (p *ttyPort) Close() error {
	if !p.closed.CompareAndSwap(false, true) {
		return nil
	}
	p.wake.Write([]byte{0})
	p.mu.Lock() // every Read and Write has returned
	defer p.mu.Unlock()
	p.wake.Close()
	unix.IoctlSetPointerInt(p.fd, unix.TIOCFLUSH, unix.TCIOFLUSH)
	return unix.Close(p.fd)
}
