package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const pending = "pending.json"

var errSession = errors.New("session unavailable or transfer incomplete, inspect the observation and use resume for an active session")
var errHold = errors.New("creation outcome uncertain, inspect the test library and pending checkpoint before any further upload")
var errFile = errors.New("use an unchanged, nonempty regular fixture with a supported extension and simple filename")
var fileName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,180}$`)
var types = map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".heic": "image/heic", ".heif": "image/heif", ".dng": "image/x-adobe-dng", ".cr2": "image/x-canon-cr2", ".nef": "image/x-nikon-nef", ".arw": "image/x-sony-arw", ".mp4": "video/mp4", ".mov": "video/quicktime"}

func mediaType(name string) string { return types[strings.ToLower(filepath.Ext(name))] }
func validFile(name string) bool   { return fileName.MatchString(name) && mediaType(name) != "" }

type checkpoint struct {
	Account                  string
	Case, File, SHA, Session string
	Size, Chunk              int64
	Creating                 bool
}
type item struct {
	ID, Filename  string
	MediaMetadata struct {
		Width, Height, CreationTime string
		Video                       struct{ Status string }
	}
}
type receipt struct{ ID, File, SHA, Account string }

func (l *lab) openFixture(name string) (*os.File, error) {
	dir := filepath.Join(l.dir, "fixtures")
	info, err := os.Lstat(dir)
	if !validFile(name) || err != nil || !info.IsDir() {
		return nil, errFile
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errFile
	}
	defer root.Close()
	info, err = root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, errFile
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, errFile
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		f.Close()
		return nil, errFile
	}
	return f, nil
}
func digest(f *os.File) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, io.NewSectionReader(f, 0, 1<<63-1))
	if err != nil {
		return "", 0, errFile
	}
	return fmt.Sprintf("%x", h.Sum(nil)), n, nil
}

// Refuse foreign upload endpoints, even if supplied by a session checkpoint.
func (l *lab) request(ctx context.Context, o *observation, method, target string, h http.Header, body io.Reader, size int64) (http.Header, []byte, error) {
	base, _ := url.Parse(l.api)
	u, err := url.Parse(target)
	if err != nil || u.User != nil || u.Scheme != base.Scheme || u.Host != base.Host {
		return nil, nil, errSession
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, nil, errSession
	}
	if h != nil {
		req.Header = h
	}
	req.ContentLength = size
	o.HTTP = 0
	res, err := l.client.Do(req)
	if err != nil {
		return nil, nil, errSession
	}
	defer res.Body.Close()
	o.HTTP = res.StatusCode
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || res.StatusCode != 200 {
		return nil, nil, errSession
	}
	return res.Header, b, nil
}

func (l *lab) start(ctx context.Context, p *checkpoint, o *observation) error {
	h := http.Header{}
	h.Set("Content-Type", "application/octet-stream")
	h.Set("X-Goog-Upload-Protocol", "resumable")
	h.Set("X-Goog-Upload-Command", "start")
	h.Set("X-Goog-Upload-Content-Type", mediaType(p.File))
	h.Set("X-Goog-Upload-Raw-Size", strconv.FormatInt(p.Size, 10))
	h.Set("X-Goog-Upload-File-Name", p.File)
	headers, _, err := l.request(ctx, o, "POST", l.api+"/uploads", h, nil, 0)
	if err != nil {
		return errors.New("could not start upload, check status, account permissions and media type")
	}
	p.Session = headers.Get("X-Goog-Upload-URL")
	unit, err := strconv.ParseInt(headers.Get("X-Goog-Upload-Chunk-Granularity"), 10, 64)
	if p.Session == "" || err != nil || unit <= 0 || unit > 1<<30 {
		return errors.New("invalid session or missing chunk granularity")
	}
	p.Chunk = max(1, (8<<20)/unit) * unit
	return l.save(pending, p)
}

func (l *lab) query(ctx context.Context, p *checkpoint, o *observation) (int64, error) {
	h := http.Header{}
	h.Set("X-Goog-Upload-Command", "query")
	head, _, err := l.request(ctx, o, "POST", p.Session, h, nil, 0)
	if err != nil || head.Get("X-Goog-Upload-Status") != "active" {
		return 0, errSession
	}
	off, err := strconv.ParseInt(head.Get("X-Goog-Upload-Size-Received"), 10, 64)
	if err != nil || off < 0 || off >= p.Size {
		return 0, errSession
	}
	o.Offset = &off
	return off, nil
}

// net/http can still be reading a request body when a failed request returns.
type countedReader struct {
	io.Reader
	n atomic.Int64
}

func (r *countedReader) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	r.n.Add(int64(n))
	return n, err
}

func (l *lab) transfer(ctx context.Context, id, file string, interrupt, resume bool) (result error) {
	p := checkpoint{Case: id, File: file, Account: l.account}
	err := l.load(pending, &p)
	if !resume && !os.IsNotExist(err) {
		return errors.New("pending transfer exists, inspect it before starting a new upload")
	}
	if resume {
		if err != nil || !caseName.MatchString(p.Case) || p.Chunk <= 0 || p.Chunk > 1<<30 {
			return errors.New("no valid checkpoint")
		}
		if p.Account != l.account {
			return errIdentity
		}
		if p.Creating {
			return errHold
		}
	}
	f, err := l.openFixture(p.File)
	if err != nil {
		return err
	}
	defer f.Close()
	hash, size, err := digest(f)
	if err != nil || size == 0 || resume && (hash != p.SHA || size != p.Size) {
		return errFile
	}
	p.SHA, p.Size = hash, size
	o := observation{Case: p.Case, SHA: hash, Size: size, Stage: "start_failed"}
	start := time.Now()
	defer func() {
		o.Elapsed = time.Since(start).Milliseconds()
		if err := l.record(o); err != nil && result == nil {
			result = err
		}
	}()
	var off int64
	if resume {
		o.Stage = "query_failed"
		off, err = l.query(ctx, &p, &o)
		if err != nil {
			return err
		}
	} else if err = l.start(ctx, &p, &o); err != nil {
		return err
	}

	// For a short file, stop before sending the final (only) chunk.
	if interrupt && p.Size <= p.Chunk {
		o.Stage = "paused_before_bytes"
		return nil
	}
	o.Stage = "transfer_incomplete"
	var token string
	for off < p.Size {
		n := min(p.Chunk, p.Size-off)
		h := http.Header{}
		h.Set("Content-Type", "application/octet-stream")
		h.Set("X-Goog-Upload-Offset", strconv.FormatInt(off, 10))
		command := "upload"
		if off+n == p.Size {
			command = "upload, finalize"
		}
		h.Set("X-Goog-Upload-Command", command)
		r := &countedReader{Reader: io.NewSectionReader(f, off, n)}
		_, b, err := l.request(ctx, &o, "POST", p.Session, h, r, n)
		read := r.n.Load()
		o.Sent += read
		if err != nil || read != n {
			return errSession
		}
		off += n
		if interrupt {
			o.Stage = "paused"
			return nil
		}
		if off == p.Size {
			token = strings.TrimSpace(string(b))
		}
	}
	if token == "" {
		return errSession
	}
	o.Stage = "source_changed"
	if now, n, err := digest(f); err != nil || now != hash || n != size {
		return errFile
	}
	// Persist the hold BEFORE batchCreate. Losing the response must never
	// turn a resume command into another creation attempt.
	p.Creating = true
	p.Session = ""
	if err = l.save(pending, p); err != nil {
		return err
	}
	return l.create(ctx, p, token, &o)
}

func (l *lab) create(ctx context.Context, p checkpoint, token string, o *observation) error {
	o.Stage = "creation_uncertain"
	b, _ := json.Marshal(map[string]any{"newMediaItems": []any{map[string]any{"simpleMediaItem": map[string]string{"fileName": p.File, "uploadToken": token}}}})
	_, data, err := l.request(ctx, o, "POST", l.api+"/mediaItems:batchCreate", http.Header{"Content-Type": {"application/json"}}, bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return errHold
	}
	var batch struct {
		NewMediaItemResults []struct {
			Status    *struct{ Code int }
			MediaItem item
		}
	}
	if json.Unmarshal(data, &batch) != nil || len(batch.NewMediaItemResults) != 1 {
		return errHold
	}
	r := batch.NewMediaItemResults[0]
	if r.Status != nil && r.Status.Code != 0 {
		o.ResultCode = r.Status.Code
		o.Stage = "item_rejected"
		if os.Remove(filepath.Join(l.dir, pending)) != nil {
			return errLocal
		}
		return errors.New("Google rejected the item, review the per-item code")
	}
	if r.MediaItem.ID == "" {
		return errHold
	}
	if l.save(p.Case+".json", receipt{r.MediaItem.ID, p.File, p.SHA, l.account}) != nil {
		return errHold
	}
	o.Stage = "creation_acknowledged"
	o.describe(r.MediaItem, p.File)
	if os.Remove(filepath.Join(l.dir, pending)) != nil {
		return errLocal
	}
	return nil
}

func (o *observation) describe(m item, file string) {
	o.ID = fingerprint(m.ID)
	if m.Filename != "" {
		match := m.Filename == file
		o.NameMatch = &match
	}
	meta := m.MediaMetadata
	o.Width, o.Height, o.Capture, o.Video = meta.Width, meta.Height, meta.CreationTime, meta.Video.Status
}
func (l *lab) check(ctx context.Context, id string) error {
	var r receipt
	if l.load(id+".json", &r) != nil || r.ID == "" {
		return errors.New("no local receipt for this case")
	}
	start := time.Now()
	if r.Account != l.account {
		return errIdentity
	}
	o := observation{Case: id, SHA: r.SHA, Stage: "read_unavailable"}
	_, b, err := l.request(ctx, &o, "GET", l.api+"/mediaItems/"+url.PathEscape(r.ID), nil, nil, 0)
	o.Elapsed = time.Since(start).Milliseconds()
	var m item
	if err == nil && json.Unmarshal(b, &m) == nil && m.ID == r.ID {
		o.Stage = "item_observed"
		o.describe(m, r.File)
	}
	if err := l.record(o); err != nil {
		return err
	}
	if o.Stage == "read_unavailable" {
		return errors.New("could not read this item, presence remains unknown")
	}
	return nil
}
