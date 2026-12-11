// Package server implements NestNAS's HTTP API and web UI hosting.
package server

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/vault"
)

const (
	cookieName = "nestnas_session"
	sessionTTL = 7 * 24 * time.Hour
	maxJSON    = 1 << 20
)

type session struct {
	user    string
	expires time.Time
}

type usageEntry struct {
	bytes int64
	at    time.Time
}

type Server struct {
	// mon must stay the first field: its 64-bit counters are updated atomically, and only the
	// start of an allocated struct is 64-bit aligned on 32-bit ARM (e.g. older Raspberry Pis).
	mon monitor

	st      *config.Store
	Version string
	Port    int

	mu           sync.Mutex
	sessions     map[string]session
	fails        map[string][]time.Time // ip -> recent failed logins
	usage        map[string]usageEntry
	davKey       []byte
	davCache     map[string]davEntry
	vault        *vault.Vault
	conv         converter
	smart        smartState
	moving       int32 // 1 while the storage is being moved to a new location
	activeWrites int32 // uploads in progress
	smove        storageMove
	lan          netState     // Network tab: recent NestNAS users by address, name cache, scans
	upd          updater      // Settings: checking for and installing updates
	trust        trustedState // trusted address: Let's Encrypt certificate for a DuckDNS name
	convRunning  int32
	thumbs       *thumbCache
	thumbSem     chan struct{}
	home         string     // NestNAS settings folder (auto-unlock key lives here)
	autoAt       time.Time  // last auto-unlock attempt
	TLSPort      int        // 0 = HTTPS disabled
	SetupPort    int        // 0 = device-setup page disabled
	caPEM        []byte     // public CA certificate served at /ca.crt
	caPrint      string     // its SHA-256 fingerprint
	idMu         sync.Mutex // serialises stamping a storage identity
	okPath       string     // storage path whose identity marker was verified recently
	okAt         time.Time  // when it was verified
	relocAt      time.Time  // last time we scanned for the drive at a new location

	Mux *http.ServeMux
}

func New(st *config.Store, version string, port int) *Server {
	s := &Server{st: st, Version: version, Port: port,
		sessions: map[string]session{}, fails: map[string][]time.Time{}, usage: map[string]usageEntry{},
		davKey: newDavKey(), davCache: map[string]davEntry{}, vault: vault.New(),
		thumbs: newThumbCache(48 << 20), thumbSem: make(chan struct{}, 3)}
	m := http.NewServeMux()
	s.Mux = m
	go s.snapshotLoop()
	go s.monitorLoop()
	s.smart.kick = make(chan struct{}, 1)
	go s.smartLoop()

	m.HandleFunc("/", s.index)
	m.HandleFunc("/s/", s.publicShare)
	m.HandleFunc("/dav", s.davRoutes())
	m.HandleFunc("/dav/", s.davRoutes())

	m.HandleFunc("/api/status", s.status)
	m.HandleFunc("/api/setup", s.setup)
	m.HandleFunc("/api/login", s.login)
	m.HandleFunc("/api/setup/browse", s.browse)
	m.HandleFunc("/api/setup/mkdir", s.browseMkdir)
	m.HandleFunc("/api/logout", s.logout)

	m.HandleFunc("/api/me", s.authed(s.me))
	m.HandleFunc("/api/password", s.authed(s.changePassword))
	m.HandleFunc("/api/list", s.authed(s.list))
	m.HandleFunc("/api/folder-shares", s.authed(s.folderShares))
	m.HandleFunc("/api/folder-shares/revoke", s.authed(s.revokeFolderShare))
	m.HandleFunc("/api/shared-files", s.authed(s.sharedFiles))
	m.HandleFunc("/api/download", s.authed(s.download))
	m.HandleFunc("/api/upload", s.authed(s.upload))
	m.HandleFunc("/api/view", s.authed(s.view))
	m.HandleFunc("/api/thumb", s.authed(s.thumb))
	m.HandleFunc("/api/backup/check", s.authed(s.backupCheck))
	m.HandleFunc("/api/zip", s.authed(s.zipFolder))
	m.HandleFunc("/api/zipmany", s.authed(s.zipMany))
	m.HandleFunc("/api/search", s.authed(s.searchAPI))
	m.HandleFunc("/api/smart", s.authed(s.smartStatus))
	m.HandleFunc("/api/smart/faces", s.adminOnly(s.smartFaces))
	m.HandleFunc("/api/people", s.authed(s.peopleList))
	m.HandleFunc("/api/people/photos", s.authed(s.peoplePhotos))
	m.HandleFunc("/api/people/photo", s.authed(s.peopleInPhoto))
	m.HandleFunc("/api/people/edit", s.authed(s.peopleEdit))
	m.HandleFunc("/api/face", s.authed(s.faceImage))
	m.HandleFunc("/api/smart/enable", s.adminOnly(s.smartEnable))
	m.HandleFunc("/api/smart/disable", s.adminOnly(s.smartDisable))
	m.HandleFunc("/api/monitor", s.adminOnly(s.monitorAPI))
	m.HandleFunc("/api/versions", s.authed(s.versionsAPI))
	m.HandleFunc("/api/versions/download", s.authed(s.versionDownload))
	m.HandleFunc("/api/versions/restore", s.authed(s.versionRestore))
	m.HandleFunc("/api/versions/delete", s.authed(s.versionDelete))
	m.HandleFunc("/api/snapshots", s.authed(s.snapshotsList))
	m.HandleFunc("/api/snapshots/create", s.authed(s.snapshotCreate))
	m.HandleFunc("/api/snapshots/delete", s.authed(s.snapshotDelete))
	m.HandleFunc("/api/snapshots/browse", s.authed(s.snapshotBrowse))
	m.HandleFunc("/api/snapshots/download", s.authed(s.snapshotDownload))
	m.HandleFunc("/api/snapshots/restore", s.authed(s.snapshotRestore))
	m.HandleFunc("/api/snapshots/auto", s.adminOnly(s.snapshotAuto))
	m.HandleFunc("/api/trash", s.authed(s.trashList))
	m.HandleFunc("/api/trash/restore", s.authed(s.trashRestore))
	m.HandleFunc("/api/trash/delete", s.authed(s.trashDelete))
	m.HandleFunc("/api/trash/empty", s.authed(s.trashEmpty))
	m.HandleFunc("/api/mkdir", s.authed(s.mkdir))
	m.HandleFunc("/api/delete", s.authed(s.remove))
	m.HandleFunc("/api/rename", s.authed(s.rename))
	m.HandleFunc("/api/move", s.authed(s.moveItems))
	m.HandleFunc("/api/storage", s.adminOnly(s.storageInfo))
	m.HandleFunc("/api/storage/browse", s.adminOnly(s.storageBrowse))
	m.HandleFunc("/api/storage/mkdir", s.adminOnly(s.storageMkdir))
	m.HandleFunc("/api/storage/move", s.adminOnly(s.storageMoveStart))
	m.HandleFunc("/api/network", s.adminOnly(s.network))
	m.HandleFunc("/api/about", s.authed(s.about))
	m.HandleFunc("/api/qr", s.authed(s.qrCode))
	m.HandleFunc("/api/update", s.adminOnly(s.updateCheck))
	m.HandleFunc("/api/update/install", s.adminOnly(s.updateInstall))
	m.HandleFunc("/api/network/scan", s.adminOnly(s.networkScan))
	m.HandleFunc("/api/trusted", s.adminOnly(s.trustedAPI))
	m.HandleFunc("/api/trusted/off", s.adminOnly(s.trustedOff))
	m.HandleFunc("/api/shares", s.authed(s.listShares))
	m.HandleFunc("/api/share", s.authed(s.createShare))
	m.HandleFunc("/api/share/delete", s.authed(s.deleteShare))

	m.Handle("/fonts/", s.fonts())
	m.HandleFunc("/manifest.webmanifest", s.manifest)
	m.HandleFunc("/icon.png", s.icon)
	m.HandleFunc("/icon-512.png", s.icon512)
	m.HandleFunc("/favicon.svg", s.favicon)
	m.HandleFunc("/mark.png", s.mark)
	m.HandleFunc("/apple-touch-icon.png", s.icon)
	m.HandleFunc("/ca.crt", s.serveCA)
	m.HandleFunc("/ca.cer", s.serveCADER)
	m.HandleFunc("/NestNAS.mobileconfig", s.serveProfile)
	m.HandleFunc("/api/vault", s.authed(s.vaultInfo))
	m.HandleFunc("/api/vault/unlock", s.adminOnly(s.vaultUnlock))
	m.HandleFunc("/api/vault/lock", s.adminOnly(s.vaultLock))
	m.HandleFunc("/api/vault/convert", s.adminOnly(s.vaultConvert))
	m.HandleFunc("/api/vault/passphrase", s.adminOnly(s.vaultPassphrase))
	m.HandleFunc("/api/vault/autounlock", s.adminOnly(s.vaultAutoUnlock))
	m.HandleFunc("/api/system", s.adminOnly(s.system))
	m.HandleFunc("/api/users", s.adminOnly(s.users))
	m.HandleFunc("/api/users/add", s.adminOnly(s.addUser))
	m.HandleFunc("/api/users/delete", s.adminOnly(s.deleteUser))
	m.HandleFunc("/api/users/quota", s.adminOnly(s.setQuota))
	return s
}

// Handler wraps the mux with security headers and CSRF protection.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		if r.TLS != nil {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			// Cross-site request forgery defence: a browser-sent Origin must match our Host.
			if o := r.Header.Get("Origin"); o != "" {
				if u, err := url.Parse(o); err != nil || u.Host != r.Host {
					jerr(w, 403, "bad origin")
					return
				}
			}
		}
		if r.URL.Path == "/api/monitor" { // the monitor's own polling is not traffic
			s.Mux.ServeHTTP(w, r)
			return
		}
		if r.Body != nil && r.Body != http.NoBody {
			r.Body = countReader{r.Body, &s.mon.in}
		}
		s.Mux.ServeHTTP(countWriter{w, &s.mon.out}, r)
	})
}

// ---------- helpers ----------

func jsonOut(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func jerr(w http.ResponseWriter, code int, msg string) {
	jsonOut(w, code, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSON)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		jerr(w, 400, "bad request")
		return false
	}
	return true
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}
