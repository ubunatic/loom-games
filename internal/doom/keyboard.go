package doom

import (
	"sync/atomic"
	"time"
)

// kittyReplyWait is how long the reply to the Kitty keyboard query may take
// before the terminal counts as unsupported. It is generous for slow links.
const kittyReplyWait = 5 * time.Second

// keyboardCheck waits for that reply. asked is set when the query is written;
// the input reader sets confirmed.
type keyboardCheck struct {
	asked     time.Time
	confirmed atomic.Bool
}

func (k *keyboardCheck) overdue(now time.Time) bool {
	return k != nil && !k.confirmed.Load() && now.Sub(k.asked) >= kittyReplyWait
}
