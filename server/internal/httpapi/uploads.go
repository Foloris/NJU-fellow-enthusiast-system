package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/service"
)

const maxUpload = 5 << 20

var imageExtensions = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}

// 浏览器录音常见容器：Chrome 为 WebM，Firefox 为 Ogg，Safari 为 MP4，另外兼容 WAV 与 MP3。
// Go 的内容嗅探对部分音频容器返回 video/* 或 application/ogg，这里一并放行。
var audioExtensions = map[string]string{
	"audio/webm":      ".webm",
	"video/webm":      ".webm",
	"audio/ogg":       ".ogg",
	"application/ogg": ".ogg",
	"audio/mp4":       ".m4a",
	"video/mp4":       ".m4a",
	"audio/x-m4a":     ".m4a",
	"audio/mpeg":      ".mp3",
	"audio/wav":       ".wav",
	"audio/wave":      ".wav",
	"audio/x-wav":     ".wav",
}

func (a *API) upload(w http.ResponseWriter, r *http.Request, _ model.User) error {
	return a.saveUpload(w, r, uploadSpec{
		field:     "image",
		extensions: imageExtensions,
		parseErr:  "图片不能超过5MB，请使用正确的上传格式",
		missing:   "请选择图片",
		tooLarge:  "图片不能超过5MB",
		badType:   "仅支持JPG、PNG、WebP或GIF图片",
	})
}

func (a *API) uploadAudio(w http.ResponseWriter, r *http.Request, _ model.User) error {
	return a.saveUpload(w, r, uploadSpec{
		field:     "audio",
		extensions: audioExtensions,
		parseErr:  "语音不能超过5MB，请使用正确的录音格式",
		missing:   "请先录制语音",
		tooLarge:  "语音不能超过5MB",
		badType:   "仅支持WebM、Ogg、MP4、MP3或WAV格式的语音",
	})
}

type uploadSpec struct {
	field      string
	extensions map[string]string
	parseErr   string
	missing    string
	tooLarge   string
	badType    string
}

func (a *API) saveUpload(w http.ResponseWriter, r *http.Request, spec uploadSpec) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+(1<<20))
	if err := r.ParseMultipartForm(maxUpload + (1 << 20)); err != nil {
		return &service.Error{Status: 400, Message: spec.parseErr}
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	f, _, err := r.FormFile(spec.field)
	if err != nil {
		return &service.Error{Status: 400, Message: spec.missing}
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxUpload+1))
	if err != nil {
		return err
	}
	if len(data) > maxUpload {
		return &service.Error{Status: 400, Message: spec.tooLarge}
	}
	extension, ok := spec.extensions[http.DetectContentType(data)]
	if !ok {
		return &service.Error{Status: 400, Message: spec.badType}
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return err
	}
	name := hex.EncodeToString(random) + extension
	path := filepath.Join(a.cfg.UploadDir, name)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(path)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	writeJSON(w, 201, struct {
		URL string `json:"url"`
	}{"/uploads/" + name})
	return nil
}
