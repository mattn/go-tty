package tty

import (
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestCloseWhileReading(t *testing.T) {
	device, err := Open()
	if err != nil {
		t.Skipf("Windows console unavailable: %v", err)
	}
	readDone := make(chan error, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		for {
			if _, _, err := device.ReadRune(); err != nil {
				readDone <- err
				return
			}
		}
	}()
	<-started
	time.Sleep(100 * time.Millisecond)
	closed := make(chan error, 1)
	go func() { closed <- device.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not return while ReadRune was blocked")
	}
	select {
	case err := <-readDone:
		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("ReadRune error = %v, want os.ErrClosed", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ReadRune did not return after Close")
	}
	if _, _, err := device.ReadRune(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("ReadRune after Close error = %v, want os.ErrClosed", err)
	}
}

func TestCloseWindowsConsoleHandles(t *testing.T) {
	handle, err := syscall.Open("CONOUT$", syscall.O_RDWR, 0)
	if err != nil {
		t.Skipf("Windows console unavailable: %v", err)
	}
	console := os.NewFile(uintptr(handle), "CONOUT$")
	t.Cleanup(func() { console.Close() })

	redirected, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { redirected.Close() })

	for _, tc := range []struct {
		name   string
		stdout *os.File
	}{
		{"console stdout", console},
		{"redirected stdout", redirected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldStdout := os.Stdout
			os.Stdout = tc.stdout
			device, err := Open()
			os.Stdout = oldStdout
			if err != nil {
				t.Fatal(err)
			}

			input, output := device.Input(), device.Output()
			t.Cleanup(func() { input.Close() })
			if output != tc.stdout {
				t.Cleanup(func() { output.Close() })
			}
			if err := device.Close(); err != nil {
				t.Fatal(err)
			}
			if input.Fd() != ^uintptr(0) {
				t.Error("Close left the input handle open")
			}
			if closed, want := output.Fd() == ^uintptr(0), tc.stdout == redirected; closed != want {
				t.Errorf("output closed = %t, want %t", closed, want)
			}
			if tc.stdout.Fd() == ^uintptr(0) {
				t.Error("Close closed standard output")
			}
		})
	}
}
