package controller

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"loginTest/api"
	"loginTest/response"
)

const (
	attachmentMaxUploadSize = 150 << 20 // 150 MB（nginx ssemarket.cn:443 client_max_body_size 200m 之内）
	attachmentCOSPrefix     = "attachment/"
)

// UploadAttachment 发帖编辑器通用附件上传：文件存 COS，返回可长期访问的公开 URL（前端 uploadFile 契约：{fileURL, fileName, message}）。
func UploadAttachment(c *gin.Context) {
	user, ok := requireLoginUser(c)
	if !ok {
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		response.Response(c, http.StatusBadRequest, 400, nil, "请选择要上传的文件")
		return
	}
	if file.Size <= 0 {
		response.Response(c, http.StatusBadRequest, 400, nil, "不能上传空文件")
		return
	}
	if file.Size > attachmentMaxUploadSize {
		response.Response(c, http.StatusBadRequest, 400, nil, "文件不能超过150MB")
		return
	}

	safeName := filepath.Base(file.Filename)
	safeName = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' {
			return '_'
		}
		return r
	}, safeName)
	ext := strings.ToLower(filepath.Ext(safeName))

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		response.Response(c, http.StatusInternalServerError, 500, nil, "生成存储路径失败")
		return
	}
	cosKey := fmt.Sprintf("%s%d/%s/%d%s", attachmentCOSPrefix, user.ID, hex.EncodeToString(b), time.Now().UnixNano(), ext)

	f, err := file.Open()
	if err != nil {
		response.Response(c, http.StatusInternalServerError, 500, nil, "无法读取文件")
		return
	}
	defer f.Close()

	if err := api.UploadFile(cosKey, f); err != nil {
		response.Response(c, http.StatusInternalServerError, 500, nil, "文件上传失败")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"fileURL":  api.GetUrl(cosKey),
		"fileName": safeName,
		"message":  "上传成功",
	})
}
