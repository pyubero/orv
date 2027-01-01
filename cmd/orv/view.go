package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

const (
	defaultPort = 6780
	viewName    = "view" // in stateDir; locked while a dashboard runs, and says which
	// Set for the server that --background starts, which gets the open port as
	// file 3 and the locked file as file 4.
	handedOver = "ORV_VIEW_HANDED_OVER"
)

// dashboard is a running server.
type dashboard struct {
	pid     int
	address string
}

func cmdView(args []string) error {
	fs := newFlags("view")
	port := fs.Int("port", defaultPort, "the `port` to listen on; 0 picks a free one")
	noOpen := fs.Bool("no-open", false, "don't open a browser")
	background := fs.Bool("background", false, "leave it running without a terminal, and open a browser only if it wasn't running yet")
	stop := fs.Bool("stop", false, "stop this project's dashboard, wherever it was started")
	if _, err := parse(fs, args, "view [--port N] [--no-open] [--background]\n       orv view --stop", 0); err != nil {
		return err
	}
	path, err := projectLog()
	if err != nil {
		return err
	}
	if *stop {
		return stopView(path)
	}
	st, err := load()
	if err != nil {
		return err
	}
	if os.Getenv(handedOver) != "" {
		os.Unsetenv(handedOver)
		// Otherwise the browser would hold the lock after the server has ended.
		syscall.CloseOnExec(3)
		syscall.CloseOnExec(4)
		listener, err := net.FileListener(os.NewFile(3, "port"))
		if err != nil {
			return err
		}
		return serve(listener, os.NewFile(4, viewName), path, len(st.Questions), !*noOpen, true)
	}

	lock, running, err := claimView(path)
	if err != nil {
		return err
	}
	if lock == nil {
		say("Dashboard: %s\n", running.address)
		if *background || *noOpen {
			say("It was already running, so no browser was opened.\n")
			return nil
		}
		say("It was already running; `orv view --stop` ends it.\n")
		if !xdgOpen(running.address) {
			note("couldn't open a browser; open the address yourself")
		}
		return nil
	}
	chosen := false
	fs.Visit(func(f *flag.Flag) { chosen = chosen || f.Name == "port" })
	// Only this machine can connect to a loopback address.
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil && !chosen {
		// Probably another project's dashboard.
		listener, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return err
	}
	address := "http://" + listener.Addr().String()
	if _, err := exec.LookPath("notify-send"); err != nil {
		note("notify-send isn't installed, so new questions show in the dashboard, but not on the desktop")
	}
	if *background {
		open := !*noOpen && hasDesktop()
		if err := detach(listener, lock, projectDir(path), open); err != nil {
			return fmt.Errorf("starting the dashboard: %w", err)
		}
		how := "opened a browser"
		if !open {
			how = "opened no browser"
		}
		say("Dashboard: %s\nStarted it in the background and %s. `orv view --stop` ends it.\n", address, how)
		return nil
	}
	say("Dashboard: %s\nPress Ctrl+C to stop.\n", address)
	return serve(listener, lock, path, len(st.Questions), !*noOpen, false)
}

func serve(listener net.Listener, lock *os.File, path string, seen int, open, background bool) error {
	defer lock.Close()
	address := "http://" + listener.Addr().String()
	if _, err := lock.WriteAt(fmt.Appendf(nil, "%d %s\n", os.Getpid(), address), 0); err != nil {
		return err
	}
	if open && !xdgOpen(address) {
		note("couldn't open a browser; open the address yourself")
	}
	go announce(path, seen, background)
	server := &http.Server{Handler: guard(routes()), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(listener)
}

// claimView makes this process the project's only dashboard until the returned
// file is closed or the process ends for any reason. If there is one already,
// the file is nil.
func claimView(log string) (*os.File, dashboard, error) {
	path := filepath.Join(filepath.Dir(log), viewName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, dashboard{}, err
	}
	for range 50 { // another one may be starting, and not say where it is yet
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, dashboard{}, f.Truncate(0)
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EINTR {
			f.Close()
			return nil, dashboard{}, fmt.Errorf("locking %s: %w", path, err)
		}
		var d dashboard
		data, _ := os.ReadFile(path)
		if n, _ := fmt.Sscan(string(data), &d.pid, &d.address); n == 2 && d.pid > 1 {
			f.Close()
			return nil, d, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	f.Close()
	return nil, dashboard{}, errors.New("another dashboard is starting but doesn't answer; try again")
}

// detach starts the server in a session of its own, so that it goes on when
// the agent or terminal that asked for it ends.
func detach(listener net.Listener, lock *os.File, dir string, open bool) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	port, err := listener.(*net.TCPListener).File()
	if err != nil {
		return err
	}
	defer port.Close()
	server := exec.Command(self, "view", fmt.Sprintf("--no-open=%t", !open))
	server.Dir = dir // an agent's own worktree may be removed
	server.Env = append(os.Environ(), handedOver+"=1")
	server.ExtraFiles = []*os.File{port, lock}
	server.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return server.Start()
}

func stopView(path string) error {
	lock, running, err := claimView(path)
	if err != nil {
		return err
	}
	if lock != nil {
		lock.Close()
		say("No dashboard is running for this project\n")
		return nil
	}
	if err := syscall.Kill(running.pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf("stopping the dashboard: %w", err)
	}
	for range 50 {
		if lock, _, err = claimView(path); err != nil {
			return err
		}
		if lock != nil {
			lock.Close()
			say("Stopped the dashboard at %s\n", running.address)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("the dashboard at %s doesn't stop; its process is %d", running.address, running.pid)
}

// xdgOpen shows an address in the browser, or a file in the program for its kind.
func xdgOpen(what string) bool {
	opener := exec.Command("xdg-open", what)
	if opener.Start() != nil {
		return false
	}
	go opener.Wait()
	return true
}

// hasDesktop tells whether a browser would have somewhere to open. Over SSH,
// for example, it doesn't.
func hasDesktop() bool {
	_, err := exec.LookPath("xdg-open")
	return err == nil && (os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "")
}
