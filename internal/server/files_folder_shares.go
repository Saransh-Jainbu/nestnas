package server

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/fsx"
)

// sharePath rejects ambiguous paths and symlinks, including links that would
// resolve inside the owner's files but outside the folder named by the grant.
func sharePath(root, rel string) (string, error) {
	rel = strings.Trim(rel, "/")
	for _, part := range strings.Split(rel, "/") {
		if rel == "" {
			break
		}
		if !fsx.ValidName(part) || !filepath.IsLocal(part) || internalName(part) ||
			strings.HasPrefix(part, ".") && strings.HasSuffix(part, ".part") {
			return "", fsx.ErrEscape
		}
	}
	abs, err := fsx.Resolve(root, rel)
	if err != nil {
		return "", err
	}
	for p := abs; p != root; p = filepath.Dir(p) {
		fi, err := os.Lstat(p)
		if err == nil && fi.Mode()&os.ModeSymlink != 0 {
			return "", fsx.ErrEscape
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return abs, nil
}

func (s *Server) folderShares(w http.ResponseWriter, r *http.Request, u config.User) {
	switch r.Method {
	case http.MethodGet:
		jsonOut(w, 200, map[string]any{"shares": s.st.FolderShares(u.Name)})
	case http.MethodPost:
		var input struct {
			Recipient string
			Path      string
			Write     bool
		}
		if !readJSON(w, r, &input) {
			return
		}
		root, err := s.userRoot(u.Name)
		if err != nil {
			jerr(w, 503, "Storage unavailable")
			return
		}
		rel := strings.Trim(input.Path, "/")
		abs, err := sharePath(root, rel)
		if err != nil || rel == "" {
			jerr(w, 400, "Choose a folder inside your Files tab")
			return
		}
		if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
			jerr(w, 400, "Choose an existing folder")
			return
		}
		share, err := s.st.AddFolderShare(u.Name, strings.ToLower(strings.TrimSpace(input.Recipient)), rel, input.Write)
		switch err {
		case nil:
			jsonOut(w, 201, share)
		case config.ErrExists:
			jerr(w, 409, "This folder is already shared with that user")
		case config.ErrInvalid:
			jerr(w, 400, "Choose another NestNAS user")
		default:
			jerr(w, 500, "Could not save the folder share")
		}
	default:
		jerr(w, 405, "Method not allowed")
	}
}

func (s *Server) revokeFolderShare(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	var input struct{ ID string }
	if !readJSON(w, r, &input) {
		return
	}
	switch s.st.DeleteFolderShare(u.Name, input.ID) {
	case nil:
		jsonOut(w, 200, map[string]bool{"ok": true})
	case config.ErrNotFound:
		jerr(w, 404, "Folder share not found")
	default:
		jerr(w, 500, "Could not remove the folder share")
	}
}

func (s *Server) incomingFolderShare(recipient, id string) (config.FolderShare, config.User, string, bool) {
	for _, share := range s.st.FolderShares(recipient) {
		if share.Recipient != recipient || share.ID != id {
			continue
		}
		owner, ok := s.st.User(share.Owner)
		if !ok {
			break
		}
		root, err := s.userRoot(owner.Name)
		if err != nil {
			break
		}
		abs, err := sharePath(root, share.Path)
		if err != nil {
			break
		}
		if fi, err := os.Stat(abs); err == nil && fi.IsDir() {
			return share, owner, root, true
		}
	}
	return config.FolderShare{}, config.User{}, "", false
}

func shareTarget(root string, share config.FolderShare, rel string) (string, bool) {
	folder, err := sharePath(root, share.Path)
	if err != nil {
		return "", false
	}
	if _, err := sharePath(folder, rel); err != nil {
		return "", false
	}
	return "/" + path.Join(share.Path, rel), true
}

func (s *Server) sharedFiles(w http.ResponseWriter, r *http.Request, u config.User) {
	q := r.URL.Query()
	share, owner, root, ok := s.incomingFolderShare(u.Name, q.Get("id"))
	if !ok {
		jerr(w, 404, "Folder share not found")
		return
	}
	rel, ok := shareTarget(root, share, q.Get("path"))
	if !ok {
		jerr(w, 400, "Invalid shared folder path")
		return
	}
	q.Set("path", rel)
	r = r.Clone(r.Context())
	switch {
	case r.Method == http.MethodGet && q.Get("action") == "list":
		r.URL.RawQuery = q.Encode()
		s.list(w, r, owner)
	case r.Method == http.MethodGet && q.Get("action") == "download":
		r.URL.RawQuery = q.Encode()
		s.download(w, r, owner)
	case r.Method == http.MethodPut && q.Get("action") == "upload":
		if !share.Write {
			jerr(w, 403, "This folder is read-only")
			return
		}
		// Accept only one path component as the upload name.
		if !fsx.ValidName(q.Get("name")) {
			jerr(w, 400, "Invalid file name")
			return
		}
		if _, ok := shareTarget(root, share, path.Join(r.URL.Query().Get("path"), q.Get("name"))); !ok {
			jerr(w, 400, "Invalid shared file path")
			return
		}
		q.Del("backup")
		r.URL.RawQuery = q.Encode()
		s.upload(w, r, owner)
	default:
		jerr(w, 405, "Method not allowed")
	}
}

func sharedDAVCollection(root string) string {
	for i := 1; ; i++ {
		name := "Shared with me"
		if i > 1 {
			name = fmt.Sprintf("Shared with me (%d)", i)
		}
		if _, err := os.Lstat(filepath.Join(root, name)); errors.Is(err, os.ErrNotExist) {
			return "/" + name
		} else if err != nil {
			return ""
		}
	}
}
