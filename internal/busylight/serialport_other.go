//go:build !darwin

package busylight

import (
	"io"
	"time"

	"go.bug.st/serial"
)

// libPort bounds the library's Write, which otherwise waits forever for a
// device that has stopped reading: purging the output buffer aborts it.
type libPort struct{ serial.Port }

func openSerial(name string) (io.ReadWriteCloser, error) {
	p, err := serial.Open(name, &serial.Mode{BaudRate: baud})
	if err != nil {
		return nil, err
	}
	return &libPort{p}, nil
}

func (p *libPort) Write(b []byte) (int, error) {
	stall := time.AfterFunc(serialWriteStall, func() { p.Port.ResetOutputBuffer() })
	n, err := p.Port.Write(b)
	switch {
	case !stall.Stop() && n < len(b):
		return n, errWriteStalled
	case err == nil && n < len(b):
		return n, io.ErrShortWrite
	}
	return n, err
}
