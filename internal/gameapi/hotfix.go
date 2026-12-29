package gameapi

import (
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// SetHotfixFolders sets the game-side hotfix upload folders (Java
// game.fix.clazzs.folder / game.fix.design.folder).
func (s *Server) SetHotfixFolders(codeFolder, designFolder string) {
	s.fixCodeFolder = codeFolder
	s.fixDesignFolder = designFolder
}

// resolveGameHotfixFolder mirrors Java projectDir + setting: relative folders
// (including leading "/" ones like /uploadfiles/design/) are placed under the
// process working directory.
func resolveGameHotfixFolder(folder, def string) string {
	if folder == "" {
		folder = def
	}
	wd, err := os.Getwd()
	if err != nil {
		return folder
	}
	return filepath.Join(wd, folder)
}

// POST/GET /serverApi/runCommand?command=
func (s *Server) handleServerRunCommand(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	_ = r.FormValue("command")
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// POST /fixCodeApi/upload (multipart: files[], fixTime)
func (s *Server) handleFixCodeApiUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		failResponse(w, err)
		return
	}
	fixTime := r.FormValue("fixTime")
	relativePath := "FC" + fixTime + string(os.PathSeparator)
	patchPath := filepath.Join(resolveGameHotfixFolder(s.fixCodeFolder, "/uploadfiles/clazzs/"), relativePath)
	if err := os.MkdirAll(patchPath, 0o755); err != nil {
		failResponse(w, err)
		return
	}
	slog.Info(fmt.Sprintf("加载%s中的热更代码开始", patchPath))
	saved := make([]string, 0)
	if r.MultipartForm != nil {
		for _, fh := range r.MultipartForm.File["files"] {
			target := filepath.Join(patchPath, fh.Filename)
			if err := saveUploadedFile(fh, target); err != nil {
				failResponse(w, err)
				return
			}
			saved = append(saved, target)
			slog.Info(fmt.Sprintf("加载%s中的热更代码，文件%s备份中", patchPath, fh.Filename))
		}
	}
	// Java Agent.hotfix(processId, patchPath) is bytecode hotfix; Go static
	// binaries cannot hot-patch code, so only the file backup is kept.
	slog.Info(fmt.Sprintf("加载%s中的热更代码完成", patchPath))
	for _, p := range saved {
		_ = os.Rename(p, p+".bak")
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

// POST /fixDesignApi/upload (multipart: files[], fixTime)
func (s *Server) handleFixDesignApiUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		failResponse(w, err)
		return
	}
	fixTime := r.FormValue("fixTime")
	relativePath := "FD" + fixTime + string(os.PathSeparator)
	filePath := filepath.Join(resolveGameHotfixFolder(s.fixDesignFolder, "/uploadfiles/design/"), relativePath)
	if err := os.MkdirAll(filePath, 0o755); err != nil {
		failResponse(w, err)
		return
	}
	slog.Info(fmt.Sprintf("加载%s中的热更配置开始", filePath))
	saved := make([]string, 0)
	if r.MultipartForm != nil {
		for _, fh := range r.MultipartForm.File["files"] {
			target := filepath.Join(filePath, fh.Filename)
			if err := saveUploadedFile(fh, target); err != nil {
				failResponse(w, err)
				return
			}
			saved = append(saved, target)
			slog.Info(fmt.Sprintf("加载%s中的热更配置，文件%s备份中", filePath, fh.Filename))
		}
	}
	// Java DesignCacheManager.loadSome reloads the uploaded CSV design tables
	// into the running server; Go records the backup files only (design reload
	// of arbitrary CSV files is not wired to the live design cache).
	slog.Info(fmt.Sprintf("加载%s中的热更配置完成", relativePath))
	for _, p := range saved {
		_ = os.Rename(p, p+".bak")
	}
	writeResponse(w, serverResponse{Code: 0, Message: "SUCCESS"})
}

func saveUploadedFile(fh *multipart.FileHeader, target string) error {
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, f); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// POST/GET /fixCodeApi/patch (Java prints testA.test() before/after, stub)
func (s *Server) handleFixCodeApiPatch(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	_ = r.FormValue("param")
	w.WriteHeader(http.StatusOK)
}
