// 报价单生成器：Go 后端 + Vue3/Element Plus 前端，导出 A4 横版 PDF。
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"quote-gen/internal/pdf"
)

// ===== 配置（置顶） =====
const defaultPort = "8080"

// 前端构建产物嵌入二进制，实现单文件部署
//
//go:embed all:web/dist
var staticFS embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/quote/pdf", handleQuotePDF)
	mux.Handle("/", staticHandler())

	addr := ":" + port
	// 先监听端口，确保就绪后再自动打开浏览器
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("端口 %s 监听失败: %v", port, err)
	}
	log.Printf("报价单生成服务已启动: http://localhost%s", addr)
	openBrowser("http://localhost" + addr)

	if err := http.Serve(ln, mux); err != nil {
		log.Fatal(err)
	}
}

// openBrowser 调用系统默认浏览器打开页面
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("自动打开浏览器失败: %v（可手动访问 %s）", err, url)
	}
}

// staticHandler 提供内嵌的前端静态资源
func staticHandler() http.Handler {
	sub, err := fs.Sub(staticFS, "web/dist")
	if err != nil {
		log.Fatalf("静态资源加载失败: %v", err)
	}
	return http.FileServer(http.FS(sub))
}

// handleQuotePDF 接收报价单 JSON，返回 A4 横版 PDF
func handleQuotePDF(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "仅支持 POST", http.StatusMethodNotAllowed)
		return
	}
	var q pdf.Quote
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		http.Error(w, "JSON 解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if q.Title == "" {
		q.Title = "报  价  单"
	}
	if len(q.Items) == 0 {
		http.Error(w, "报价单至少需要一项内容", http.StatusBadRequest)
		return
	}

	fonts, err := embeddedFonts()
	if err != nil {
		http.Error(w, "字体加载失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := pdf.Generate(q, fonts)
	if err != nil {
		http.Error(w, "PDF 生成失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="quote.pdf"`)
	w.Write(data)
}
