package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

type davShareContextKey struct{}

type davShareMount struct {
	alias     string
	ownerPath string
}

func davSharedHref(r *http.Request, rel string, isDir bool) string {
	if mount, ok := r.Context().Value(davShareContextKey{}).(davShareMount); ok {
		rel = mount.alias + strings.TrimPrefix(rel, mount.ownerPath)
	}
	return hrefFor(rel, isDir)
}

func davVirtualProps(w io.Writer, rel, label string) {
	fmt.Fprintf(w, `<D:response><D:href>%s</D:href><D:propstat><D:prop><D:displayname>%s</D:displayname><D:resourcetype><D:collection/></D:resourcetype></D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat></D:response>`,
		xmlText(hrefFor(rel, true)), xmlText(label))
}

func (s *Server) davFolderShares(w http.ResponseWriter, r *http.Request, user config.User, root, raw string, handler davHandler) bool {
	rel := path.Clean(raw)
	collection := sharedDAVCollection(root)
	if collection == "" {
		return false
	}
	inCollection := func(p string) bool {
		return p == collection || strings.HasPrefix(p, collection+"/")
	}
	if inCollection(raw) && rel != strings.TrimRight(raw, "/") {
		http.Error(w, "Invalid shared folder path", http.StatusForbidden)
		return true
	}
	if !inCollection(rel) {
		if dest, ok := davDest(r); ok && inCollection(dest) {
			http.Error(w, "Move or copy within a single folder share", http.StatusForbidden)
			return true
		}
		return false
	}
	if s.isMoving() {
		http.Error(w, storageMovingMsg, http.StatusServiceUnavailable)
		return true
	}
	if rel == collection {
		switch r.Method {
		case "PROPFIND":
			w.Header().Set("Content-Type", `application/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?><D:multistatus xmlns:D="DAV:">`)
			davVirtualProps(w, collection, path.Base(collection))
			if r.Header.Get("Depth") != "0" {
				for _, share := range s.st.FolderShares(user.Name) {
					if share.Recipient == user.Name {
						davVirtualProps(w, collection+"/"+share.ID, path.Base(share.Path)+" ("+share.Owner+")")
					}
				}
			}
			fmt.Fprint(w, `</D:multistatus>`)
		case http.MethodGet, http.MethodHead:
			fmt.Fprintln(w, "Open this collection from your WebDAV file manager.")
		default:
			http.Error(w, "This collection is read-only", http.StatusForbidden)
		}
		return true
	}

	id, subpath, _ := strings.Cut(strings.TrimPrefix(rel, collection+"/"), "/")
	share, owner, ownerRoot, ok := s.incomingFolderShare(user.Name, id)
	if !ok {
		http.NotFound(w, r)
		return true
	}
	target, ok := shareTarget(ownerRoot, share, subpath)
	if !ok {
		http.Error(w, "Invalid shared folder path", http.StatusForbidden)
		return true
	}
	alias := collection + "/" + id
	ownerPath := "/" + share.Path
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		if target != ownerPath {
			abs, _ := davPath(ownerRoot, target)
			if fi, err := os.Stat(abs); err == nil && !fi.IsDir() {
				s.serveAttachment(w, r, abs)
				return true
			}
		}
	case "PROPFIND":
	default:
		if !share.Write || target == ownerPath {
			http.Error(w, "This location is read-only", http.StatusForbidden)
			return true
		}
	}
	r = r.Clone(context.WithValue(r.Context(), davShareContextKey{}, davShareMount{alias: alias, ownerPath: ownerPath}))
	if r.Method == "COPY" || r.Method == "MOVE" {
		dest, valid := davDest(r)
		rawDest, err := url.Parse(r.Header.Get("Destination"))
		if err != nil || strings.TrimRight(strings.TrimPrefix(rawDest.Path, davPrefix), "/") != dest {
			valid = false
		}
		if !valid || !strings.HasPrefix(dest, alias+"/") {
			http.Error(w, "Move or copy within a single folder share", http.StatusForbidden)
			return true
		}
		dest, valid = shareTarget(ownerRoot, share, strings.TrimPrefix(dest, alias+"/"))
		if !valid || dest == ownerPath {
			http.Error(w, "Invalid shared folder destination", http.StatusForbidden)
			return true
		}
		r.Header.Set("Destination", (&url.URL{Path: davPrefix + dest}).EscapedPath())
	}
	handler(w, r, owner, ownerRoot, target)
	return true
}
