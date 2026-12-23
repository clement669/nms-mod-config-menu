package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const version = "1.10.0"
const repo = "clement669/nms-mod-config-menu"
const maxExe = 60 << 20

// Release décrit la dernière version publiée.
type Release struct {
	Version string `json:"version"`
	Notes   string `json:"notes"`
	Newer   bool   `json:"newer"`

	url, digest string
	size        int64
}

var verRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

func newer(a, b string) bool {
	x, y := verRe.FindStringSubmatch(a), verRe.FindStringSubmatch(b)
	if x == nil || y == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return false
}

func get(url string, timeout time.Duration) (*http.Response, error) {
	q, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "NMSModConfig/"+version)
	q.Header.Set("Accept", "application/vnd.github+json, application/octet-stream")
	r, err := (&http.Client{Timeout: timeout}).Do(q)
	if err != nil {
		return nil, errors.New(T("u_down"))
	}
	return r, nil
}

func latest() (*Release, error) {
	r, err := get(apiBase+"/repos/"+repo+"/releases/latest", 10*time.Second)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return &Release{Version: version}, nil // rien de publié
	}
	if r.StatusCode != 200 {
		return nil, errors.New(T("u_code", "c", strconv.Itoa(r.StatusCode)))
	}
	var j struct {
		TagName string `json:"tag_name"`
		Body    string
		Assets  []struct {
			Name, Digest string
			Size         int64
			URL          string `json:"browser_download_url"`
		}
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&j); err != nil || !verRe.MatchString(j.TagName) {
		return nil, errors.New(T("u_down"))
	}
	rel := &Release{Version: strings.TrimPrefix(j.TagName, "v"), Notes: j.Body}
	for _, a := range j.Assets {
		if strings.HasSuffix(strings.ToLower(a.Name), ".exe") && strings.HasPrefix(a.URL, dlBase+"/"+repo+"/releases/download/") {
			rel.url, rel.digest, rel.size = a.URL, a.Digest, a.Size
		}
	}
	rel.Newer = newer(rel.Version, version) && rel.url != ""
	return rel, nil
}

// install télécharge la version, la contrôle, puis prend la place de l'exécutable.
func (rel *Release) install() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	want, ok := strings.CutPrefix(rel.digest, "sha256:")
	if !ok || len(want) != 64 {
		return "", errors.New(T("u_nohash"))
	}
	r, err := get(rel.url, 5*time.Minute)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "", errors.New(T("u_code", "c", strconv.Itoa(r.StatusCode)))
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, maxExe+1))
	if err != nil {
		return "", errors.New(T("u_cut"))
	}
	h := sha256.Sum256(b)
	if int64(len(b)) != rel.size || !strings.EqualFold(hex.EncodeToString(h[:]), want) || !validExe(b) {
		return "", errors.New(T("u_bad"))
	}
	tmp, old := exe+".nouveau", exe+".ancien"
	if err := os.WriteFile(tmp, b, 0o755); err != nil {
		return "", errors.New(T("u_dir"))
	}
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(tmp)
		return "", errors.New(T("u_dir"))
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(old, exe)
		os.Remove(tmp)
		return "", errors.New(T("u_dir"))
	}
	return exe, nil
}

// cleanOld efface l'ancienne version, une fois qu'elle n'est plus utilisée.
func cleanOld() {
	if exe, err := os.Executable(); err == nil {
		for i := 0; i < 20 && os.Remove(exe+".ancien") != nil; i++ {
			if _, err := os.Stat(exe + ".ancien"); err != nil {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
}
