package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Each `orv wait` locks the byte of this file that has its question's number.
// The system ends the lock with the process, so nobody seems to wait who is gone.
const waitingName = "waiting"

// markWaiting tells others that this process waits for an answer, until the
// file is closed.
func markWaiting(log string, id QID) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(filepath.Dir(log), waitingName), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	lock := syscall.Flock_t{Type: syscall.F_RDLCK, Start: int64(id), Len: 1} // several can share it
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lock); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func someoneWaits(log string, questions []*Question) (bool, error) {
	f, err := os.Open(filepath.Join(filepath.Dir(log), waitingName))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	defer f.Close()
	for _, q := range questions {
		lock := syscall.Flock_t{Type: syscall.F_WRLCK, Start: int64(q.ID), Len: 1}
		if err := syscall.FcntlFlock(f.Fd(), syscall.F_GETLK, &lock); err != nil {
			return false, err
		}
		if lock.Type != syscall.F_UNLCK {
			return true, nil
		}
	}
	return false, nil
}

// absence is an issue whose agent may be gone.
type absence struct {
	Issue  ID
	Holder string
	Last   time.Time // when the holder last wrote something, on any issue
}

// absent tells whose issue an answer to q would let go on, if nobody waits for
// it. Without a blocking question the agent may be at work, so there is none.
func (st *State) absent(q *Question, who string) (*absence, error) {
	if !q.Blocking || !q.Open() {
		return nil, nil
	}
	is := st.Issues[q.Issue-1]
	if is.Status != statusInProgress || is.Owner == who {
		return nil, nil
	}
	path, err := projectLog()
	if err != nil {
		return nil, err
	}
	if waits, err := someoneWaits(path, st.questionsOn(is.ID)); err != nil || waits {
		return nil, err
	}
	gone := &absence{Issue: is.ID, Holder: is.Owner}
	for _, e := range st.Events {
		if e.Actor == is.Owner {
			gone.Last = e.Time
		}
	}
	return gone, nil
}

// answerAndRelease also gives up the claim on the question's issue. holder is
// whoever the owner saw having it, if known, because the page may be older.
func answerAndRelease(who string, id QID, holder string, answer func() error) (*absence, error) {
	st, err := load()
	if err != nil {
		return nil, err
	}
	q, err := st.question(id)
	if err != nil {
		return nil, err
	}
	gone, err := st.absent(q, who)
	if err != nil {
		return nil, err
	}
	if gone == nil || holder != "" && holder != gone.Holder {
		return nil, fmt.Errorf("nothing was released or answered: an agent is waiting for %s now, or no other agent has an issue that it blocks; answer without releasing", id)
	}
	if err := answer(); err != nil {
		return nil, err
	}
	if err := reopenHeldBy(who, gone.Issue, "", gone.Holder); err != nil {
		return nil, fmt.Errorf("%s is answered, but not released: %w", id, err)
	}
	return gone, nil
}
