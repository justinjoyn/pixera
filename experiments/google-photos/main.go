// A disposable Google Photos experiment. It shares no state with Pixera Sync.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const usage = `Run from a private test workspace configured with PIXERA_LAB_DIR.
  fixtures                       generate unique disposable JPEGs offline
  report                         print local observations as JSON lines
  auth --live                    authorise a dedicated test account
  refresh --live                 force a token refresh and verify identity
  upload --live --case D01 --file D01.jpg [--repeat 2 | --interrupt]
  resume --live                  query and continue the interrupted session
  check --live --case D01        inspect the last returned item for this case
Only upload and resume send media. See README.md for setup and limitations.`

type lab struct {
	account string
	dir     string
	api     string
	client  *http.Client
}

var errLocal = errors.New("local state unavailable or invalid, check the private lab directory and permissions")
var caseName = regexp.MustCompile(`^(D(0[1-9]|10)|F[0-9]{2}|R[0-9]{2})$`)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	cmd := args[0]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	live := fs.Bool("live", false, "")
	name := fs.String("file", "", "")
	id := fs.String("case", "", "")
	repeat := fs.Int("repeat", 1, "")
	interrupt := fs.Bool("interrupt", false, "")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 {
		return errors.New(usage)
	}
	allowed := map[string]string{"auth": "live", "refresh": "live", "check": "live case", "upload": "live case file interrupt repeat", "resume": "live", "report": "", "fixtures": ""}
	fields, ok := allowed[cmd]
	fs.Visit(func(f *flag.Flag) {
		if !strings.Contains(" "+fields+" ", " "+f.Name+" ") {
			ok = false
		}
	})
	if !ok || (fields != "" && !*live) || ((cmd == "check" || cmd == "upload") && !caseName.MatchString(*id)) ||
		(cmd == "upload" && (!validFile(*name) || *repeat < 1 || *repeat > 5 || (*interrupt && *repeat != 1))) {
		return errors.New(usage)
	}
	dir := os.Getenv("PIXERA_LAB_DIR")
	if !filepath.IsAbs(dir) {
		return errors.New("set PIXERA_LAB_DIR to an absolute, private directory outside the checkout")
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errLocal
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return errLocal
	}
	for parent := real; ; parent = filepath.Dir(parent) {
		marker := filepath.Join(parent, ".git")
		info, err := os.Lstat(marker)
		_, headErr := os.Lstat(filepath.Join(marker, "HEAD"))
		if err == nil && (!info.IsDir() || !os.IsNotExist(headErr)) {
			return errors.New("keep lab data outside Git repositories")
		}
		if filepath.Dir(parent) == parent {
			break
		}
	}
	l := &lab{dir: real, api: "https://photoslibrary.googleapis.com/v1"}
	if cmd == "report" {
		return l.report()
	}
	lock := filepath.Join(dir, "running")
	if os.Mkdir(lock, 0700) != nil {
		return errors.New("lab busy, check for another process or a stale running directory")
	}
	defer os.Remove(lock)
	if cmd == "fixtures" {
		return l.fixtures()
	}
	started := time.Now()
	authErr := l.authorise(ctx, cmd, os.Stdin, http.DefaultTransport)
	if cmd == "refresh" || cmd == "auth" {
		event := observation{Case: "OAuth", Stage: cmd + "_verified", Elapsed: time.Since(started).Milliseconds()}
		if authErr != nil {
			event.Stage = cmd + "_failed"
		}
		if err := l.record(event); err != nil && authErr == nil {
			return err
		}
	}
	if authErr != nil {
		return authErr
	}
	switch cmd {
	case "upload":
		for i := 0; i < *repeat; i++ {
			if err := l.transfer(ctx, *id, *name, *interrupt, false); err != nil {
				return err
			}
		}
	case "resume":
		return l.transfer(ctx, "", "", false, true)
	case "check":
		return l.check(ctx, *id)
	default:
		fmt.Println("Dedicated account verified. Offline credentials saved privately.")
	}
	return nil
}

func (l *lab) load(name string, v any) error {
	path := filepath.Join(l.dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 1<<20 {
		return errLocal
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, v) != nil {
		return errLocal
	}
	return nil
}

// Replace checkpoints atomically. Never write secrets into the working tree.
func (l *lab) save(name string, v any) error {
	f, err := os.CreateTemp(l.dir, ".state-*")
	if err != nil {
		return errLocal
	}
	defer os.Remove(f.Name())
	if json.NewEncoder(f).Encode(v) != nil || f.Sync() != nil {
		f.Close()
		return errLocal
	}
	if f.Close() != nil || os.Rename(f.Name(), filepath.Join(l.dir, name)) != nil {
		return errLocal
	}
	return nil
}

func fingerprint(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

// Only these fields belong in the human-visible experiment log. Never log
// request URLs, raw responses, account identifiers, filenames or API errors.
type observation struct {
	Time       time.Time `json:"utc"`
	Case       string    `json:"case"`
	Stage      string    `json:"stage"`
	SHA        string    `json:"sha256,omitempty"`
	Size       int64     `json:"size,omitempty"`
	Sent       int64     `json:"media_bytes_read_for_http"`
	Offset     *int64    `json:"resumed_at,omitempty"`
	HTTP       int       `json:"http,omitempty"`
	ResultCode int       `json:"item_code,omitempty"`
	ID         string    `json:"id_sha256,omitempty"`
	NameMatch  *bool     `json:"filename_matches,omitempty"`
	Width      string    `json:"width,omitempty"`
	Height     string    `json:"height,omitempty"`
	Capture    string    `json:"creation_time,omitempty"`
	Video      string    `json:"video_status,omitempty"`
	Elapsed    int64     `json:"elapsed_ms"`
}

func (l *lab) record(o observation) error {
	o.Time = time.Now().UTC()
	f, err := os.OpenFile(filepath.Join(l.dir, "observations.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return errLocal
	}
	err = json.NewEncoder(f).Encode(o)
	if f.Close() != nil || err != nil {
		return errLocal
	}
	return json.NewEncoder(os.Stdout).Encode(o)
}
func (l *lab) report() error {
	f, err := os.Open(filepath.Join(l.dir, "observations.jsonl"))
	if err != nil {
		return errors.New("no readable observations yet")
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for {
		var o observation
		if err := d.Decode(&o); err == io.EOF {
			return nil
		} else if err != nil {
			return errLocal
		}
		if json.NewEncoder(os.Stdout).Encode(o) != nil {
			return errLocal
		}
	}
}

func (l *lab) fixtures() error {
	dir := filepath.Join(l.dir, "fixtures")
	if os.MkdirAll(dir, 0700) != nil {
		return errLocal
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return errLocal
	}
	for i := 1; i <= 10; i++ {
		var seed [8]byte
		if _, err := rand.Read(seed[:]); err != nil {
			return errors.New("fixture seed unavailable")
		}
		img := image.NewRGBA(image.Rect(0, 0, 800, 600))
		for y := 0; y < 600; y++ {
			for x := 0; x < 800; x++ {
				img.SetRGBA(x, y, color.RGBA{uint8(x/4) + seed[0], uint8(y/3) + seed[1], seed[(x/100+y/100)%8], 255})
			}
		}
		f, err := os.OpenFile(filepath.Join(dir, fmt.Sprintf("D%02d.jpg", i)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return errLocal
		}
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 94})
		if f.Close() != nil || err != nil {
			return errLocal
		}
	}
	fmt.Println("Fixtures D01.jpg to D10.jpg prepared. Existing files were left untouched.")
	return nil
}
