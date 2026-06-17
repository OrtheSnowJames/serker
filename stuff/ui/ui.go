package ui

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"serker/stuff/config"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ANSI styling helpers.
const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	clearLine   = "\r\033[K"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// outMu serializes terminal writes so concurrent reporters don't garble output.
var outMu sync.Mutex

// Reporter abstracts how progress is shown. The animated reporter is used for a
// single package; the prefixed reporter is used when fetching several packages
// concurrently (so their output stays readable and doesn't fight over the line).
type Reporter interface {
	Info(msg string)
	Step(label string, fn func() (string, error)) error
	Clone(name, repoURL, dest string) error
	Complete(title string, files []string)
	Fail(label string, err error)
}

// AnimatedReporter renders spinners and a live clone progress bar.
type AnimatedReporter struct{}

func (AnimatedReporter) Info(msg string) { Info(msg) }

func (AnimatedReporter) Step(label string, fn func() (string, error)) error {
	return RunStep(label, fn)
}

func (AnimatedReporter) Clone(name, repoURL, dest string) error {
	if err := CloneWithProgress(repoURL, dest); err != nil {
		Fail("Clone "+name, err)
		return err
	}
	StepDone("Cloned " + name)
	return nil
}

func (AnimatedReporter) Complete(title string, files []string) { Complete(title, files) }

func (AnimatedReporter) Fail(label string, err error) { Fail(label, err) }

// PrefixReporter writes plain, mutex-guarded lines prefixed with the package
// name. It is safe to use from multiple goroutines at once.
type PrefixReporter struct {
	prefix string
}

func NewPrefixReporter(name string) *PrefixReporter {
	return &PrefixReporter{prefix: name}
}

func (p *PrefixReporter) print(msg string) {
	outMu.Lock()
	defer outMu.Unlock()
	fmt.Printf("%s%s[%s]%s %s\n", colorBold, colorCyan, p.prefix, colorReset, msg)
}

func (p *PrefixReporter) Info(msg string) { p.print(msg) }

func (p *PrefixReporter) Step(label string, fn func() (string, error)) error {
	p.print(label + "...")
	out, err := fn()
	if err != nil {
		p.print(fmt.Sprintf("%s%s failed: %v%s", colorRed, label, err, colorReset))
		out = strings.TrimSpace(out)
		if out != "" {
			outMu.Lock()
			for _, l := range strings.Split(out, "\n") {
				fmt.Printf("%s%s[%s]%s   %s%s%s\n", colorBold, colorCyan, p.prefix, colorReset, colorDim, l, colorReset)
			}
			outMu.Unlock()
		}
		return err
	}
	p.print(fmt.Sprintf("%s%s ✓%s", colorGreen, label, colorReset))
	return nil
}

func (p *PrefixReporter) Clone(name, repoURL, dest string) error {
	p.print("cloning...")
	out, err := exec.Command("git", "clone", repoURL, dest).CombinedOutput()
	if err != nil {
		p.print(fmt.Sprintf("%sclone failed: %v%s", colorRed, err, colorReset))
		if s := strings.TrimSpace(string(out)); s != "" {
			p.print(s)
		}
		return err
	}
	p.print(fmt.Sprintf("%scloned ✓%s", colorGreen, colorReset))
	return nil
}

func (p *PrefixReporter) Complete(title string, files []string) {
	p.print(fmt.Sprintf("%s%s (%d file(s)) ✓%s", colorGreen, title, len(files), colorReset))
}

func (p *PrefixReporter) Fail(label string, err error) {
	p.print(fmt.Sprintf("%s%s: %v%s", colorRed, label, err, colorReset))
}

// Info prints a top-level informational line.
func Info(msg string) {
	fmt.Printf("%s%s•%s %s\n", colorBold, colorCyan, colorReset, msg)
}

// Detail prints a dimmed, indented secondary line.
func Detail(msg string) {
	fmt.Printf("  %s%s%s\n", colorDim, msg, colorReset)
}

func EnvLines() []string {
	missing := config.MissingEnvPaths()

	lines := make([]string, 0, len(missing))
	for _, m := range missing {
		lines = append(lines,
			fmt.Sprintf(
				"export %s=\"%s:$%s\"",
				m.Var,
				m.Dir,
				m.Var,
			),
		)
	}

	return lines
}

// EnvPathHint warns about any serker install directories that exist but aren't
// on the user's environment paths, printing ready-to-paste export lines.
func EnvPathHint() {
	/*
		lines := EnvLines()

		if len(lines) == 0 {
			return
		}

		Warn(
			"Some install directories aren't on your environment paths. Add these to your shell profile (e.g. ~/.zshrc):",
			lines,
		)
	*/ // use eval "$(serker env)"

	Warn(
		"Some install directories aren't on your environment paths. Use eval \"$(serker env)\" to add serker to your environment paths.",
		nil,
	)
}

func Env() {
	for _, line := range EnvLines() {
		fmt.Println(line)
	}
}

// Warn prints a yellow warning banner followed by indented lines.
func Warn(title string, lines []string) {
	fmt.Println()
	fmt.Printf("%s%s! %s%s\n", colorBold, colorYellow, title, colorReset)
	for _, l := range lines {
		fmt.Printf("    %s%s%s\n", colorYellow, l, colorReset)
	}
}

// StepDone prints a green check mark for a completed step.
func StepDone(label string) {
	fmt.Printf("%s%s✓%s %s\n", colorBold, colorGreen, colorReset, label)
}

// Fail prints a red cross for a failed step.
func Fail(label string, err error) {
	fmt.Printf("%s%s✗%s %s%s%s\n", colorBold, colorRed, colorReset, label, colorDim, "")
	if err != nil {
		fmt.Printf("  %s%s%s\n", colorRed, err.Error(), colorReset)
	}
}

// Spinner is a simple animated, single-line progress indicator.
type Spinner struct {
	label string
	stop  chan struct{}
	done  chan struct{}
	once  sync.Once
}

func NewSpinner(label string) *Spinner {
	return &Spinner{
		label: label,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
}

func (s *Spinner) Start() {
	go func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		i := 0
		for {
			select {
			case <-s.stop:
				close(s.done)
				return
			case <-ticker.C:
				fmt.Printf("%s%s%s%s %s", clearLine, colorCyan, spinnerFrames[i%len(spinnerFrames)], colorReset, s.label)
				i++
			}
		}
	}()
}

func (s *Spinner) Stop() {
	s.once.Do(func() {
		close(s.stop)
		<-s.done
		fmt.Print(clearLine)
	})
}

// RunStep runs fn while showing an animated spinner, then prints a success or
// failure marker. The combined command output is shown only on failure.
func RunStep(label string, fn func() (string, error)) error {
	s := NewSpinner(label)
	s.Start()
	out, err := fn()
	s.Stop()

	if err != nil {
		Fail(label, err)
		out = strings.TrimSpace(out)
		if out != "" {
			for _, line := range strings.Split(out, "\n") {
				fmt.Printf("  %s%s%s\n", colorDim, line, colorReset)
			}
		}
		return err
	}
	StepDone(label)
	return nil
}

// Complete prints a final success banner.
func Complete(title string, files []string) {
	fmt.Println()
	fmt.Printf("%s%s%s%s\n", colorBold, colorGreen, title, colorReset)
	if len(files) == 0 {
		Detail("(no new files were installed)")
		return
	}
	fmt.Printf("  %sinstalled %d file(s):%s\n", colorDim, len(files), colorReset)
	for _, f := range files {
		fmt.Printf("    %s+%s %s\n", colorGreen, colorReset, f)
	}
}

var gitProgressRe = regexp.MustCompile(`(Receiving objects|Resolving deltas|Compressing objects|Counting objects):\s+(\d+)%`)

// CloneWithProgress runs `git clone` and renders a live progress bar by parsing
// git's --progress output.
func CloneWithProgress(repoURL, dest string) error {
	cmd := exec.Command("git", "clone", "--progress", repoURL, dest)

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(stderr)
	scanner.Split(scanLinesCR)

	lastPhase := ""
	for scanner.Scan() {
		line := scanner.Text()
		m := gitProgressRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		phase := m[1]
		pct, _ := strconv.Atoi(m[2])

		if lastPhase != "" && lastPhase != phase {
			fmt.Println() // finish the previous phase's bar
		}
		lastPhase = phase
		renderBar(phase, pct)
	}
	if lastPhase != "" {
		fmt.Println()
	}

	return cmd.Wait()
}

func renderBar(label string, percent int) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	const width = 28
	filled := percent * width / 100
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	fmt.Printf("%s%s%-18s%s [%s%s%s] %3d%%", clearLine, colorCyan, label, colorReset, colorGreen, bar, colorReset, percent)
}

// scanLinesCR splits on both '\r' and '\n' so we can read git's carriage-return
// based progress updates as individual tokens.
func scanLinesCR(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
