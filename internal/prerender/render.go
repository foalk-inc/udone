package prerender

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/foalk-inc/udone/internal/browser"
)

// watchScript runs in each page before the app: it notes when the DOM last
// changed, and the errors nothing caught.
const watchScript = `(() => {
  const w = { errors: [], changed: 0 };
  Object.defineProperty(window, "__udonePrerender", { value: w });
  addEventListener("error", (e) => { w.errors.push(String((e.error && e.error.stack) || e.message)); });
  addEventListener("unhandledrejection", (e) => { w.errors.push("unhandled rejection: " + String((e.reason && e.reason.stack) || e.reason)); });
  new MutationObserver(() => { w.changed = performance.now(); })
    .observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
})()`

// stateScript says whether the page has loaded, how long its DOM has not
// changed since, and the errors so far.
const stateScript = `(() => {
  const w = window.__udonePrerender;
  const nav = performance.getEntriesByType("navigation")[0];
  const loaded = document.readyState === "complete" && nav && nav.loadEventEnd > 0;
  return { complete: Boolean(w && loaded), quiet: w && loaded ? performance.now() - Math.max(w.changed, nav.loadEventEnd) : 0, errors: w ? w.errors : [] };
})()`

// collectScript gives what the page shows, in the elements of the ids
// %s lists, and where its links go.
const collectScript = `((ids) => {
  const mounts = {};
  for (const id of ids) {
    const el = document.getElementById(id);
    if (el && el.childNodes.length > 0) mounts[id] = el.innerHTML;
  }
  const links = [...document.querySelectorAll("a[href]")].filter((a) => !a.hasAttribute("download")).map((a) => a.href);
  return { rendered: { mounts, title: document.title }, links };
})(%s)`

// timing is how long a page has to render, and how long it must be still
// to count as rendered.
type timing struct {
	timeout time.Duration
	quiet   time.Duration
}

// pageResult is what rendering a page found.
type pageResult struct {
	rendered rendered
	links    []string // as the browser resolved them
}

// network counts a page's requests that have not ended, and when one last
// started or ended.
type network struct {
	mu       sync.Mutex
	inFlight map[string]bool
	changed  time.Time
	failed   []string
}

func (n *network) listen(method string, params json.RawMessage) {
	var e struct {
		RequestID string `json:"requestId"`
	}
	if json.Unmarshal(params, &e) != nil {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	switch method {
	case "Network.requestWillBeSent":
		n.inFlight[e.RequestID] = true
	case "Network.loadingFinished", "Network.loadingFailed":
		delete(n.inFlight, e.RequestID)
	default:
		return
	}
	n.changed = time.Now()
}

// idle reports whether no request is in flight, nor has started or ended
// within quiet.
func (n *network) idle(quiet time.Duration) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.inFlight) == 0 && time.Since(n.changed) >= quiet
}

func (n *network) failures() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.failed...)
}

// render opens url in a page of b and waits until it is rendered: loaded,
// with no request in flight and its DOM unchanged for t.quiet. It then
// takes what the elements of mounts hold, and the page's links. An error
// thrown that nothing caught fails the page.
func render(ctx context.Context, b *browser.Browser, url string, mounts []string, t timing) (pageResult, error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	n := &network{inFlight: map[string]bool{}, changed: time.Now()}
	failures := browser.RequestFailures(func(request string) {
		n.mu.Lock()
		defer n.mu.Unlock()
		n.failed = append(n.failed, request)
	})
	page, err := b.Open(ctx, url, watchScript, func(method string, params json.RawMessage) {
		failures(method, params)
		n.listen(method, params)
	})
	if err != nil {
		return pageResult{}, err
	}
	defer page.Close()
	tick := time.NewTicker(t.quiet / 4)
	defer tick.Stop()
	for {
		var state struct {
			Complete bool     `json:"complete"`
			Quiet    float64  `json:"quiet"`
			Errors   []string `json:"errors"`
		}
		// A page that is navigating fails to evaluate for a moment: not yet.
		if err := page.Eval(ctx, stateScript, &state); err == nil {
			if len(state.Errors) > 0 {
				return pageResult{}, fmt.Errorf("the page threw: %s", state.Errors[0])
			}
			if state.Complete && time.Duration(state.Quiet*float64(time.Millisecond)) >= t.quiet && n.idle(t.quiet) {
				break
			}
		}
		select {
		case <-ctx.Done():
			err := fmt.Errorf("not rendered within %s", t.timeout)
			if failed := n.failures(); len(failed) > 0 {
				err = fmt.Errorf("%w; requests that failed: %s", err, strings.Join(failed, ", "))
			}
			return pageResult{}, err
		case <-tick.C:
		}
	}
	ids, err := json.Marshal(mounts)
	if err != nil {
		return pageResult{}, err
	}
	var out struct {
		Rendered rendered `json:"rendered"`
		Links    []string `json:"links"`
	}
	if err := page.Eval(ctx, fmt.Sprintf(collectScript, ids), &out); err != nil {
		return pageResult{}, err
	}
	if len(out.Rendered.Mounts) == 0 {
		err := errors.New("the app rendered nothing into " + strings.Join(prefixed("#", mounts), ", "))
		if failed := n.failures(); len(failed) > 0 {
			err = fmt.Errorf("%w; requests that failed: %s", err, strings.Join(failed, ", "))
		}
		return pageResult{}, err
	}
	return pageResult{rendered: out.Rendered, links: out.Links}, nil
}

func prefixed(prefix string, names []string) []string {
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = prefix + name
	}
	return out
}
