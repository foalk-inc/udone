package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// reporter, in the check's index.html, tells the harness what the preview
// shows, and which page shows it: life is new with each page, so an edit
// updated the page in place if it stayed. It clicks the button when told.
const reporter = `<script>
const life = Math.random().toString(36).slice(2);
const report = () => parent.postMessage({
  source: "udone-play", type: "check", life,
  text: document.getElementById("root").innerText,
  margin: getComputedStyle(document.body).marginTop,
}, "*");
new MutationObserver(report).observe(document.documentElement, { subtree: true, childList: true, characterData: true });
addEventListener("message", (e) => { if (e.data === "udone-check-click") document.querySelector("button")?.click(); });
report();
</script>`

// checkApp is the Counter app of framework with a reporter in its page.
func checkApp(framework string) map[string]string {
	files := counterApp(framework)
	files["index.html"] = strings.Replace(files["index.html"], `<div id="root"></div>`, `<div id="root"></div>`+reporter, 1)
	return files
}

// check runs, for each framework, the edits whose outcome the preview must
// get right: one to a component, updated in place, which keeps React's
// state, as udone dev does; one to a style sheet, in place too; one to
// index.html, which loads the page anew; and an error, then its fix, which
// shows the app again.
func check(ctx context.Context, c *chromeClient, baseURL string, timeout time.Duration) error {
	for _, framework := range []string{"react", "solid", "preact"} {
		if err := checkFramework(ctx, c, baseURL+"/udone-check/"+framework+"/", framework, timeout); err != nil {
			return fmt.Errorf("%s: %w", framework, err)
		}
		fmt.Printf("check %s: ok\n", framework)
	}
	return nil
}

func checkFramework(ctx context.Context, c *chromeClient, url, framework string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var bctx struct {
		ID string `json:"browserContextId"`
	}
	if err := c.call(ctx, "", "Target.createBrowserContext", nil, &bctx); err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = c.call(cleanup, "", "Target.disposeBrowserContext", map[string]any{"browserContextId": bctx.ID}, nil) // not actionable: the check is over
	}()
	_, sid, err := openTab(ctx, c, bctx.ID)
	if err != nil {
		return err
	}
	if err := c.call(ctx, sid, "Page.navigate", map[string]any{"url": url}, nil); err != nil {
		return err
	}

	const last = `(window.__benchMessages || []).filter((m) => m.type === "check").at(-1) || {}`
	// wait waits until cond, JavaScript, holds of the preview's last report
	// as r.
	wait := func(step, cond string) error {
		expr := `(() => { const r = ` + last + `; return Boolean(` + cond + `); })()`
		for {
			if got, err := c.eval(ctx, sid, expr); err == nil && got == "true" {
				return nil
			}
			select {
			case <-ctx.Done():
				report, _ := c.eval(context.Background(), sid, `JSON.stringify(`+last+`)`)
				errs, _ := c.eval(context.Background(), sid, `JSON.stringify((window.__benchMessages || []).filter((m) => m.type === "error"))`)
				return fmt.Errorf("%s: %s not seen; last report %s, errors %s, console %q", step, cond, report, errs, c.consoleTail())
			case <-time.After(30 * time.Millisecond):
			}
		}
	}
	life := func() (string, error) { return c.eval(ctx, sid, `(`+last+`).life || ""`) }
	shown := func() (string, error) { return c.eval(ctx, sid, `window.__benchShown || ""`) }
	set := func(name, code string) error {
		_, err := c.eval(ctx, sid, fmt.Sprintf(`window.__benchSet(%q, %q)`, name, code))
		return err
	}
	// expectShown checks how the preview showed the last build, and that
	// the page is the one it was, or not.
	expectShown := func(step, want, before string, same bool) error {
		got, err := shown()
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("%s: preview %s, want %s", step, got, want)
		}
		now, err := life()
		if err != nil {
			return err
		}
		if (now == before) != same {
			return fmt.Errorf("%s: page kept is %v, want %v", step, now == before, same)
		}
		return nil
	}

	files := checkApp(framework)
	hot := framework != "preact" // Preact has no HMR in udone dev either

	if err := wait("load", `r.text?.includes("count is 0")`); err != nil {
		return err
	}
	first, err := life()
	if err != nil {
		return err
	}
	if _, err := c.eval(ctx, sid, `window.__benchClick()`); err != nil {
		return err
	}
	if err := wait("click", `r.text?.includes("count is 1")`); err != nil {
		return err
	}

	// A component: in place where the framework has HMR.
	app := strings.Replace(files["src/App.tsx"], "<h1>", "<h1>Edited ", 1)
	if err := set("src/App.tsx", app); err != nil {
		return err
	}
	if err := wait("component edit", `r.text?.includes("Edited")`); err != nil {
		return err
	}
	want := map[bool]string{true: "updated", false: "loaded"}[hot]
	if err := expectShown("component edit", want, first, hot); err != nil {
		return err
	}
	if framework == "react" {
		// Fast Refresh keeps the Counter's state.
		if err := wait("state kept", `r.text?.includes("count is 1")`); err != nil {
			return err
		}
	}
	current, err := life()
	if err != nil {
		return err
	}

	// A style sheet: in place for every framework.
	if err := set("src/style.css", strings.Replace(files["src/style.css"], "margin:2rem", "margin:3rem", 1)); err != nil {
		return err
	}
	if err := wait("style edit", `r.margin === "48px"`); err != nil {
		return err
	}
	if err := expectShown("style edit", "updated", current, true); err != nil {
		return err
	}

	// index.html: the page anew.
	if err := set("index.html", strings.Replace(files["index.html"], "<head>", "<head><title>Edited</title>", 1)); err != nil {
		return err
	}
	if err := wait("page edit", `r.life !== `+jsString(current)+` && r.text?.includes("count is 0")`); err != nil {
		return err
	}
	if err := expectShown("page edit", "loaded", current, false); err != nil {
		return err
	}

	// An error, then its fix.
	if err := set("src/components/Counter.tsx", `export function Counter() { throw new Error("check-boom"); }`); err != nil {
		return err
	}
	if err := wait("error", `(window.__benchMessages || []).some((m) => m.type === "error" && String(m.message).includes("check-boom"))`); err != nil {
		return err
	}
	if err := set("src/components/Counter.tsx", files["src/components/Counter.tsx"]); err != nil {
		return err
	}
	if err := wait("fix", `r.text?.includes("count is 0") && r.text?.includes("Edited")`); err != nil {
		return err
	}
	if got, err := shown(); err != nil || got != "loaded" {
		return errors.Join(err, fmt.Errorf("fix: preview %s, want loaded", got))
	}
	return nil
}

// jsString renders s as a JavaScript string literal.
func jsString(s string) string {
	return fmt.Sprintf("%q", s)
}

// consoleTail is the last of what the pages logged as errors and warnings.
func (c *chromeClient) consoleTail() string {
	c.logMu.Lock()
	defer c.logMu.Unlock()
	return strings.Join(c.consoleLogs, " | ")
}
