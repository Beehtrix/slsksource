package serve

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Live 2026-12-14: a peer that had put us in its queue ("Queued, Remotely")
// began to send one second after the first-byte wait ended, and the play had
// already answered 502 although the press budget had time left and no other
// copy (and no search) was possible. With nobody else to ask, a queued
// transfer is waited for until the press budget is nearly spent.
func TestSoleCopyQueuedAtThePeerIsWaitedForWithinTheBudget(t *testing.T) {
	s, d, down, inc := setup(t)
	all := content()
	d.state = "Queued, Remotely"
	s.FirstByte, s.Stall = 300*time.Millisecond, 20*time.Second
	d.onStart = func() {
		time.Sleep(700 * time.Millisecond) // after the first-byte wait, inside the budget
		d.mu.Lock()
		d.state = "InProgress"
		d.mu.Unlock()
		dir := filepath.Join(inc, "peer", "music", "Metallica")
		_ = os.MkdirAll(dir, 0o755)
		p := filepath.Join(dir, `03 Bitch (_Rough Mix_).flac`)
		_ = os.WriteFile(p, all, 0o644)
		final := filepath.Join(down, "Metallica")
		_ = os.MkdirAll(final, 0o755)
		_ = os.Rename(p, filepath.Join(final, `03 Bitch (_Rough Mix_).flac`))
	}
	r, _ := http.NewRequest(http.MethodGet, "/play/id/0", nil)
	r = r.WithContext(WithBudget(r.Context(), 2500*time.Millisecond))
	w := httptest.NewRecorder()
	s.Play(w, r, "peer", track)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), all) {
		t.Fatalf("status %d, %d of %d bytes", w.Code, w.Body.Len(), len(all))
	}
}

// Still no byte when the budget is nearly spent: the press ends then, not later.
func TestSoleQueuedCopyStillEndsByTheBudget(t *testing.T) {
	s, d, _, _ := setup(t)
	d.state = "Queued, Remotely"
	s.FirstByte, s.Stall = 300*time.Millisecond, 20*time.Second
	const budget = 1200 * time.Millisecond
	code, took := budgetPlay(s, budget)
	if code != http.StatusBadGateway {
		t.Errorf("status %d, want 502", code)
	}
	if took > budget+time.Second {
		t.Errorf("took %s, budget %s", took, budget)
	}
}
