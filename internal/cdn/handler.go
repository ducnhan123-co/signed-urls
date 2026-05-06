package cdn

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go-crawl/internal/config"
	"go-crawl/internal/signer"
	"go-crawl/internal/storage"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	storage       storage.Storage
	signer        *signer.Signer
	defaultImage  string
	defaultData   []byte
	defaultType   string
}

func NewHandler(store storage.Storage, s *signer.Signer, cfg *config.ImageConfig) *Handler {
	return &Handler{
		storage:      store,
		signer:       s,
		defaultImage: cfg.DefaultImage,
		defaultData:  loadDefaultImage(),
		defaultType:  "image/jpeg",
	}
}

func loadDefaultImage() []byte {
	path := filepath.Join("web", "static", "default-news.jpg")
	data, err := os.ReadFile(path)
	if err != nil {
		return make([]byte, 0)
	}
	return data
}

func (h *Handler) Serve(c *gin.Context) {
	fullPath := "/" + strings.TrimPrefix(c.Request.URL.Path, "/cdn/")
	key := strings.TrimPrefix(fullPath, "/")

	expiresStr := c.Query("expires")
	signature := c.Query("signature")

	if expiresStr == "" || signature == "" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "missing expires or signature"})
		return
	}

	expires, err := strconv.ParseInt(expiresStr, 10, 64)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "invalid expires"})
		return
	}

	if time.Now().Unix() > expires {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "url expired"})
		return
	}

	cdnPath := "/cdn/" + key
	if !h.signer.Verify(cdnPath, expiresStr, signature) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "invalid signature"})
		return
	}

	// Special handling for default image path
	if strings.HasSuffix(key, h.defaultImage) && !strings.Contains(key, "news/") {
		h.serveDefault(c)
		return
	}

	exists, err := h.storage.ObjectExists(c.Request.Context(), key)
	if err != nil || !exists {
		h.serveDefault(c)
		return
	}

	reader, err := h.storage.GetObject(c.Request.Context(), key)
	if err != nil {
		h.serveDefault(c)
		return
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	contentType := detectContentType(data)
	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "public, max-age=31536000")
	c.Data(http.StatusOK, contentType, data)
}

func (h *Handler) serveDefault(c *gin.Context) {
	if len(h.defaultData) > 0 {
		c.Header("Content-Type", h.defaultType)
		c.Header("X-Image-Status", "default")
		c.Data(http.StatusOK, h.defaultType, h.defaultData)
		return
	}

	c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "image not found"})
}

func detectContentType(data []byte) string {
	if len(data) < 4 {
		return "application/octet-stream"
	}
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return "image/jpeg"
	}
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47}) {
		return "image/png"
	}
	if bytes.HasPrefix(data, []byte{0x52, 0x49, 0x46, 0x46}) && bytes.Contains(data[8:], []byte{0x57, 0x45, 0x42, 0x50}) {
		return "image/webp"
	}
	return "application/octet-stream"
}

func DetectContentTypePath(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "application/octet-stream"
	}
	return detectContentType(data)
}
