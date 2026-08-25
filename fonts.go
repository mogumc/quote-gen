package main

import (
	"embed"
	"sync"

	"quote-gen/internal/pdf"
)

// 字体嵌入二进制，实现真正单文件部署（无需随 exe 携带 fonts/ 目录）
//
//go:embed fonts/msyh.ttf fonts/msyhbd.ttf
var fontsFS embed.FS

var (
	fontsOnce sync.Once
	fontsData pdf.Fonts
	fontsErr  error
)

// embeddedFonts 返回内嵌字体字节。字体在首次调用时读取并缓存，
// 避免每次生成 PDF 都重复读取 ~36MB 字体导致内存膨胀。
func embeddedFonts() (pdf.Fonts, error) {
	fontsOnce.Do(func() {
		fontsData.Regular, fontsErr = fontsFS.ReadFile("fonts/msyh.ttf")
		if fontsErr != nil {
			return
		}
		fontsData.Bold, fontsErr = fontsFS.ReadFile("fonts/msyhbd.ttf")
	})
	return fontsData, fontsErr
}
