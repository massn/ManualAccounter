package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

type pendingEntry struct {
	name  string
	path  string
	entry Entry
}

// input asks for the valuation and gain of every account in the data directory
// and appends them to the account files.
func input(args []string) error {
	fs := flag.NewFlagSet("input", flag.ExitOnError)
	dataDir := fs.String("data", "data", "directory of account json files")
	if err := fs.Parse(args); err != nil {
		return err
	}

	paths, err := filepath.Glob(filepath.Join(*dataDir, "*.json"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no account json files in %s", *dataDir)
	}
	sort.Strings(paths)

	in := bufio.NewScanner(os.Stdin)
	now := time.Now()
	pending := []pendingEntry{}
	fmt.Println("Enter the current values. Leave valuation empty to skip the account.")
	for _, p := range paths {
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		account, err := getLocalAcconut(p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		fmt.Printf("\n[%s]\n", name)
		if last, ok := latestEntry(*account); ok {
			fmt.Printf("  last  %s  valuation %s  gain %s\n",
				last.Time.Local().Format("2006-01-02 15:04"), formatAmount(last.Valuation), formatAmount(last.Gain))
		}
		val, ok, err := askAmount(in, "  valuation: ", true)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("  skipped")
			continue
		}
		gain, _, err := askAmount(in, "  gain: ", false)
		if err != nil {
			return err
		}
		pending = append(pending, pendingEntry{name: name, path: p, entry: Entry{Time: now, Valuation: val, Gain: gain}})
	}

	if len(pending) == 0 {
		fmt.Println("\nNothing to save.")
		return nil
	}
	fmt.Println("\nTo be saved:")
	for _, pe := range pending {
		fmt.Printf("  %-10s valuation %s  gain %s\n", pe.name, formatAmount(pe.entry.Valuation), formatAmount(pe.entry.Gain))
	}
	answer, err := ask(in, "Save? [y/N]: ")
	if err != nil {
		return err
	}
	if a := strings.ToLower(answer); a != "y" && a != "yes" {
		fmt.Println("Discarded.")
		return nil
	}

	for _, pe := range pending {
		account, err := getLocalAcconut(pe.path)
		if err != nil {
			return fmt.Errorf("%s: %w", pe.path, err)
		}
		newAccount := append(*account, pe.entry)
		if err := writeLocalNewAccount(&newAccount, pe.path); err != nil {
			return fmt.Errorf("%s: %w", pe.path, err)
		}
		fmt.Printf("Saved %s\n", pe.path)
	}
	fmt.Println("Run `task data:push` to back up the data.")
	return nil
}

func latestEntry(account []Entry) (Entry, bool) {
	if len(account) == 0 {
		return Entry{}, false
	}
	latest := account[0]
	for _, e := range account[1:] {
		if e.Time.After(latest.Time) {
			latest = e
		}
	}
	return latest, true
}

// askAmount reads a number such as 1234567, 1,234,567 or -1234.5.
// When allowEmpty is true an empty answer returns ok=false.
// On a terminal, thousands separators are inserted while typing.
func askAmount(in *bufio.Scanner, prompt string, allowEmpty bool) (float64, bool, error) {
	for {
		var answer string
		var err error
		if term.IsTerminal(int(os.Stdin.Fd())) {
			answer, err = readAmountLine(prompt)
		} else {
			answer, err = ask(in, prompt)
		}
		if err != nil {
			return 0, false, err
		}
		if answer == "" && allowEmpty {
			return 0, false, nil
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(answer, ",", ""), 64)
		if err == nil {
			return v, true, nil
		}
		fmt.Println("  please enter a number")
	}
}

func ask(in *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)
	if !in.Scan() {
		if err := in.Err(); err != nil {
			return "", err
		}
		return "", errors.New("input closed")
	}
	return strings.TrimSpace(in.Text()), nil
}

// readAmountLine reads a number in raw terminal mode and redraws the line with
// thousands separators after every keystroke. It returns the digits without
// separators.
func readAmountLine(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer term.Restore(fd, state)

	buf := []byte{}
	redraw := func() {
		fmt.Print("\r" + prompt + groupDigits(string(buf)) + "\x1b[K")
	}
	redraw()
	b := make([]byte, 1)
	for {
		if _, err := os.Stdin.Read(b); err != nil {
			return "", err
		}
		c := b[0]
		switch {
		case c == '\r' || c == '\n':
			fmt.Print("\r\n")
			return string(buf), nil
		case c == 3: // Ctrl-C
			fmt.Print("\r\n")
			term.Restore(fd, state)
			os.Exit(130)
		case c == 4: // Ctrl-D
			if len(buf) == 0 {
				fmt.Print("\r\n")
				return "", errors.New("input closed")
			}
		case c == 127 || c == 8: // Backspace
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
			}
		case c == 21: // Ctrl-U
			buf = buf[:0]
		case c >= '0' && c <= '9':
			buf = append(buf, c)
		case c == '-' && len(buf) == 0:
			buf = append(buf, c)
		case c == '.' && !strings.Contains(string(buf), "."):
			buf = append(buf, c)
		case c == 0x1b: // escape sequence such as arrow keys: ignore
			continue
		}
		redraw()
	}
}

// formatAmount formats a number with thousands separators, e.g. -1,234,567.89.
func formatAmount(v float64) string {
	return groupDigits(strconv.FormatFloat(v, 'f', -1, 64))
}

// groupDigits inserts thousands separators into the integer part of a numeric
// string, keeping the sign and fractional part (even a trailing ".") as is.
func groupDigits(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac, hasFrac := strings.Cut(s, ".")
	var b strings.Builder
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if hasFrac {
		b.WriteString("." + frac)
	}
	return sign + b.String()
}
