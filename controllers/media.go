package controllers

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/gin-gonic/gin"
)

const maxImageBytes = 5 << 20

var imageName = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png|gif)$`)
var imageTypes = map[string]string{".jpg": "image/jpeg", ".png": "image/png", ".gif": "image/gif"}

func uploadDir() string {
	if dir := os.Getenv("UPLOAD_DIR"); dir != "" {
		return dir
	}
	return "uploads"
}

func imageExtension(data []byte) string {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 ||
		config.Width > 8192 || config.Height > 8192 || config.Width*config.Height > 16_000_000 {
		return ""
	}
	ext := "." + format
	if format == "jpeg" {
		ext = ".jpg"
	}
	if imageTypes[ext] == "" {
		return ""
	}
	// Decode only the first GIF frame to bound memory while preserving animation.
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return ""
	}
	return ext
}

func saveImage(data []byte, ext string) (string, error) {
	dir := uploadDir()
	if err := os.MkdirAll(dir, 0750); err != nil {
		return "", err
	}
	var id [16]byte
	rand.Read(id[:])
	name := hex.EncodeToString(id[:]) + ext
	path := filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		os.Remove(path)
		return "", err
	}
	return name, nil
}

// UploadImage expects the owner middleware and a 6 MiB request limit.
func UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "上传请求不能超过 6 MiB"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的图片"})
		return
	}
	defer file.Close()
	if header.Size > maxImageBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "图片不能超过 5 MiB"})
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法读取图片"})
		return
	}
	ext := imageExtension(data)
	if ext == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请上传有效的 JPEG、PNG 或 GIF 图片，宽高均不能超过 8192 像素，总像素不能超过 1600 万"})
		return
	}
	name, err := saveImage(data, ext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "图片保存失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"url": "/uploads/" + name})
}

func ServeImage(c *gin.Context) {
	name := c.Param("name")
	if !imageName.MatchString(name) {
		c.Status(http.StatusNotFound)
		return
	}
	root, err := os.OpenRoot(uploadDir())
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		c.Status(http.StatusNotFound)
		return
	}
	file, err := root.Open(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close()
	c.Header("Content-Type", imageTypes[filepath.Ext(name)])
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, name, info.ModTime(), file)
}
