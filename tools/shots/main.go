// Command shots captures the desktop and mobile screenshots shown in the
// laptop-and-phone mockups on the site. It reads each project's front matter
// (content/projects/*.md) and, for every project with a `preview` block or a
// `url`, loads that page in headless Chrome at a desktop and a phone size and
// writes static/img/projects/<slug>-desktop.webp and <slug>-mobile.webp.
//
// It's a separate module so chromedp never becomes a dependency of the site.
//
//	go -C tools/shots run . [-only slug] [-chrome /path/to/chrome]
//
// Chrome comes from -chrome, $CHROME_PATH, or chromedp's usual lookup.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"gopkg.in/yaml.v3"
)

// Preview mirrors the `preview` block in project front matter.
type Preview struct {
	URL   string   `yaml:"url"`   // defaults to the project's url
	Click []string `yaml:"click"` // CSS selectors clicked in order after load
	Ready string   `yaml:"ready"` // CSS selector to wait for before capturing
	Wait  int      `yaml:"wait"`  // extra settle time in ms (default 2500)
	Skip  bool     `yaml:"skip"`  // never capture this project
	// Login is a same-origin endpoint to POST JSON credentials to before the
	// capture. The body comes from $SHOTS_LOGIN, never from the content files.
	Login string `yaml:"login"`
	// Manual projects (e.g. a local dev server) are captured only with -only.
	Manual bool `yaml:"manual"`
	// CSS is added to the page just before the capture, e.g. to hide a dev
	// badge or blur details that shouldn't be published.
	CSS string `yaml:"css"`
	// ThemeKey is the localStorage key where the app stores "light"/"dark".
	// It's set before the page's scripts run; apps that follow the system
	// setting need nothing, since prefers-color-scheme is emulated too.
	ThemeKey string `yaml:"theme_key"`
}

type frontMatter struct {
	URL     string   `yaml:"url"`
	Preview *Preview `yaml:"preview"`
}

type device struct {
	name          string
	width, height int64
	scale         float64
	mobile        bool
}

// Desktop is 16:10 to fill the laptop screen; mobile is a 390 × 844 phone.
var devices = []device{
	{"desktop", 1440, 900, 1, false},
	{"mobile", 390, 844, 1, true},
}

func main() {
	root := flag.String("root", "../..", "site root (the directory holding content/)")
	only := flag.String("only", "", "capture just this project slug")
	chrome := flag.String("chrome", os.Getenv("CHROME_PATH"), "path to a Chrome or Chromium binary")
	noSandbox := flag.Bool("no-sandbox", false, "run Chrome without its sandbox (some containers need this)")
	quality := flag.Int("quality", 82, "WebP quality, 0–100")
	flag.Parse()

	targets, err := loadTargets(*root, *only)
	if err != nil {
		log.Fatal(err)
	}
	if len(targets) == 0 {
		log.Fatal("nothing to capture: no project has a url or preview.url")
	}
	out := filepath.Join(*root, "static", "img", "projects")
	if err := os.MkdirAll(out, 0o755); err != nil {
		log.Fatal(err)
	}

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Flag("hide-scrollbars", true))
	if *chrome != "" {
		opts = append(opts, chromedp.ExecPath(*chrome))
	}
	if *noSandbox {
		opts = append(opts, chromedp.NoSandbox)
	}
	alloc, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()
	// One browser for every capture. Its first Run must have no timeout, or
	// the timeout would end the browser; each capture then gets its own tab.
	browser, cancelB := chromedp.NewContext(alloc)
	defer cancelB()
	if err := chromedp.Do(browser); err != nil {
		log.Fatalf("start chrome: %v", err)
	}

	failed := 0
	for _, t := range targets {
		for _, d := range devices {
			for _, theme := range []string{"light", "dark"} {
				// <slug>-desktop.webp is light; <slug>-desktop-dark.webp is dark.
				name := fmt.Sprintf("%s-%s.webp", t.slug, d.name)
				if theme == "dark" {
					name = fmt.Sprintf("%s-%s-dark.webp", t.slug, d.name)
				}
				file := filepath.Join(out, name)
				if err := capture(browser, t, d, theme, file, int64(*quality)); err != nil {
					log.Printf("%s %s %s: %v", t.slug, d.name, theme, err)
					failed++
					continue
				}
				log.Printf("wrote %s", file)
			}
		}
	}
	if failed > 0 {
		os.Exit(1)
	}
}

type target struct {
	slug string
	p    Preview
}

func loadTargets(root, only string) ([]target, error) {
	files, err := filepath.Glob(filepath.Join(root, "content", "projects", "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []target
	for _, f := range files {
		slug := strings.TrimSuffix(filepath.Base(f), ".md")
		if strings.Contains(slug, ".") || (only != "" && slug != only) {
			continue // translations share the original's screenshots
		}
		fm, err := readFrontMatter(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		p := Preview{}
		if fm.Preview != nil {
			p = *fm.Preview
		}
		if p.URL == "" {
			p.URL = fm.URL
		}
		if p.Skip || p.URL == "" || (p.Manual && only == "") {
			continue
		}
		if p.Wait == 0 {
			p.Wait = 2500
		}
		out = append(out, target{slug, p})
	}
	if only != "" && len(out) == 0 {
		return nil, fmt.Errorf("no capturable project %q", only)
	}
	return out, nil
}

func readFrontMatter(path string) (frontMatter, error) {
	var fm frontMatter
	b, err := os.ReadFile(path)
	if err != nil {
		return fm, err
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return fm, errors.New("missing front matter")
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return fm, errors.New("unterminated front matter")
	}
	// Non-strict: the site's own loader validates every other field.
	err = yaml.NewDecoder(bytes.NewReader([]byte(s[4 : 4+end]))).Decode(&fm)
	return fm, err
}

func capture(browser context.Context, t target, d device, theme, file string, quality int64) error {
	tab, cancel := chromedp.NewContext(browser)
	defer cancel()
	ctx, cancelT := context.WithTimeout(tab, 90*time.Second)
	defer cancelT()

	vp := []chromedp.EmulateViewportOption{chromedp.EmulateScale(d.scale)}
	if d.mobile {
		vp = append(vp, chromedp.EmulatePortrait, chromedp.EmulateMobile, chromedp.EmulateTouch)
	}
	steps := []chromedp.Action[chromedp.Void]{
		chromedp.EmulateViewport(d.width, d.height, vp...),
		chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			// Reduced motion: no mid-animation frames in the capture.
			_, err := cdp.Call(ctx, tg, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
				Features: []*emulation.MediaFeature{
					{Name: "prefers-reduced-motion", Value: "reduce"},
					{Name: "prefers-color-scheme", Value: theme},
				},
			})
			return err
		}),
		chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			if t.p.ThemeKey == "" {
				return nil
			}
			js := fmt.Sprintf(`try { localStorage.setItem(%q, %q) } catch (e) {}`, t.p.ThemeKey, theme)
			_, err := cdp.Call(ctx, tg, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: js})
			return err
		}),
	}
	if t.p.Login != "" {
		body := os.Getenv("SHOTS_LOGIN")
		if body == "" {
			return errors.New("preview.login is set: put the JSON credentials in $SHOTS_LOGIN")
		}
		// Sign in from the page's own origin so the session cookie applies.
		steps = append(steps, chromedp.Navigate(t.p.URL), chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			js := fmt.Sprintf(`fetch(%q, {method: "POST", headers: {"Content-Type": "application/json"}, body: %q, credentials: "same-origin"}).then(r => r.status)`, t.p.Login, body)
			r, err := cdp.Call(ctx, tg, runtime.Evaluate, runtime.EvaluateParams{Expression: js, AwaitPromise: ptr(true), ReturnByValue: ptr(true)})
			if err != nil {
				return err
			}
			if r.ExceptionDetails != nil {
				return fmt.Errorf("login: %s", r.ExceptionDetails.Text)
			}
			if status := string(r.Result.Value); status != "200" && status != "204" {
				return fmt.Errorf("login: HTTP %s", status)
			}
			return nil
		}))
	}
	steps = append(steps,
		chromedp.Navigate(t.p.URL),
		chromedp.WaitReady(chromedp.CSS("body")),
		chromedp.Sleep(time.Duration(t.p.Wait)*time.Millisecond),
	)
	for _, sel := range t.p.Click {
		steps = append(steps,
			chromedp.WaitVisible(chromedp.CSS(sel)),
			chromedp.Click(chromedp.CSS(sel)),
			chromedp.Sleep(800*time.Millisecond),
		)
	}
	if t.p.Ready != "" {
		steps = append(steps, chromedp.WaitVisible(chromedp.CSS(t.p.Ready)), chromedp.Sleep(800*time.Millisecond))
	}
	if t.p.CSS != "" {
		steps = append(steps, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			js := fmt.Sprintf(`document.head.appendChild(Object.assign(document.createElement("style"), {textContent: %q}))`, t.p.CSS)
			_, err := cdp.Call(ctx, tg, runtime.Evaluate, runtime.EvaluateParams{Expression: js})
			return err
		}))
	}
	steps = append(steps,
		chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			_, err := cdp.Call(ctx, tg, runtime.Evaluate, runtime.EvaluateParams{Expression: "window.scrollTo(0, 0)"})
			return err
		}),
		chromedp.Sleep(300*time.Millisecond),
	)
	if err := chromedp.Do(ctx, steps...); err != nil {
		return err
	}
	img, err := chromedp.Run(ctx, func(ctx context.Context, tg *chromedp.Target) ([]byte, error) {
		r, err := cdp.Call(ctx, tg, page.CaptureScreenshot, page.CaptureScreenshotParams{
			Format:  page.CaptureScreenshotFormatWebp,
			Quality: &quality,
		})
		if err != nil {
			return nil, err
		}
		return r.Data, nil
	})
	if err != nil {
		return err
	}
	return os.WriteFile(file, img, 0o644)
}

func ptr[T any](v T) *T { return &v }
