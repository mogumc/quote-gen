// Package pdf 负责生成 A4 横版报价单 PDF。
package pdf

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"github.com/go-pdf/fpdf"
)

// ===== 数据模型 =====

// Item 报价单明细行
type Item struct {
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
	Remark   string  `json:"remark"`
}

// Quote 报价单整体（标题 / 公司信息 / 项目名称 / 日期 / 注脚 / 明细）
// Company、Footer 为可选字段，留空则对应区域不渲染
type Quote struct {
	Title       string `json:"title"`
	Company     string `json:"company"`
	ProjectName string `json:"projectName"`
	Date        string `json:"date"`
	Footer      string `json:"footer"`
	Items       []Item `json:"items"`
}

// ===== 配置（置顶） =====

// 页面常量（单位 mm），A4 横版 297x210
const (
	pageW      = 297.0
	pageH      = 210.0
	margin     = 15.0
	rowH       = 10.0                // 表格行高
	headerH    = 10.0                // 表头行高
	fontSize   = 10.0                // 正文字号(pt)
	pageBreakY = pageH - margin - 12 // 自动换页触发线
)

// 列定义：标题 / 宽度 / 表头对齐 / 数据对齐
type col struct {
	title string
	w     float64
	hAlg  string
	dAlg  string
}

var cols = []col{
	{"序号", 12, "C", "C"},
	{"项  目", 68, "C", "L"},
	{"单位", 20, "C", "C"},
	{"数量", 30, "C", "C"},
	{"单价(元)", 36, "C", "R"},
	{"总价(元)", 41, "C", "R"},
	{"备  注", 60, "C", "L"},
}

// ===== 字体 =====

// Fonts 内嵌字体字节：Regular 正体（微软雅黑）、Bold 粗体（微软雅黑粗体）
type Fonts struct {
	Regular []byte
	Bold    []byte
}

// ===== 主生成入口 =====

// Generate 生成 A4 横版报价单 PDF，返回字节流。字体为内嵌字节，无需外部文件。
func Generate(q Quote, fonts Fonts) (out []byte, err error) {
	// 防御：字体/PDF 解析异常时转为错误返回，避免 panic 打挂 HTTP 服务
	defer func() {
		if r := recover(); r != nil {
			out = nil
			err = fmt.Errorf("PDF 生成失败(panic): %v", r)
		}
	}()

	// 粗体缺失时退化用正体
	bold := fonts.Bold
	if len(bold) == 0 {
		bold = fonts.Regular
	}

	f := fpdf.New("L", "mm", "A4", "")
	f.SetMargins(margin, margin, margin)
	f.AddUTF8FontFromBytes("zh", "", fonts.Regular)
	f.AddUTF8FontFromBytes("zh", "B", bold)
	f.SetAutoPageBreak(true, 12)
	f.AliasNbPages("")
	f.SetFooterFunc(func() {
		f.SetY(-15)
		f.SetFont("zh", "", 9)
		f.SetTextColor(140, 140, 140)
		f.CellFormat(pageW-2*margin, 8, fmt.Sprintf("第 %d 页 / 共 {nb} 页", f.PageNo()), "", 0, "C", false, 0, "")
		f.SetTextColor(0, 0, 0)
	})

	if q.Title == "" {
		q.Title = "报  价  单"
	}

	// 过滤未填写项目名的空行，避免导出无意义空行
	items := make([]Item, 0, len(q.Items))
	for _, it := range q.Items {
		if strings.TrimSpace(it.Name) != "" {
			items = append(items, it)
		}
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("报价单至少需要一项已填写项目名称的内容")
	}

	f.AddPage()
	drawHead(f, q)

	// 明细表格
	total := 0.0
	f.SetFont("zh", "B", fontSize)
	drawHeaderRow(f)
	for i, it := range items {
		lineTotal := it.Quantity * it.Price
		total += lineTotal
		// 接近页底则换页并重绘表头
		if f.GetY()+rowH > pageBreakY {
			f.AddPage()
			f.SetFont("zh", "B", fontSize)
			drawHeaderRow(f)
		}
		f.SetFont("zh", "", fontSize)
		drawDataRow(f, i+1, it, lineTotal)
	}

	// 合计行（备注列含金额大写）
	f.SetFont("zh", "B", fontSize)
	drawTotalRow(f, total)

	// 注脚（可选）：表格底部、合计行下方，左对齐，支持多行；留空则不渲染
	if strings.TrimSpace(q.Footer) != "" {
		var lines []string
		for _, ln := range strings.Split(q.Footer, "\n") {
			if strings.TrimSpace(ln) != "" {
				lines = append(lines, ln)
			}
		}
		// 空间不足则换页再渲染，避免注脚压到页脚
		if f.GetY()+float64(len(lines))*6+8 > pageBreakY {
			f.AddPage()
		}
		f.Ln(6)
		f.SetFont("zh", "", 9)
		f.SetTextColor(120, 120, 120)
		for _, ln := range lines {
			f.CellFormat(pageW-2*margin, 6, fit(ln, pageW-2*margin, 9), "", 1, "L", false, 0, "")
		}
		f.SetTextColor(0, 0, 0)
	}

	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ===== 布局绘制 =====

func drawHead(f *fpdf.Fpdf, q Quote) {
	// 标题
	f.SetFont("zh", "B", 24)
	f.SetY(margin)
	f.CellFormat(pageW-2*margin, 14, q.Title, "", 1, "C", false, 0, "")
	f.Ln(2)

	// 公司信息（可选）：标题下方居中，支持多行，留空则不渲染
	if strings.TrimSpace(q.Company) != "" {
		f.SetFont("zh", "", 11)
		for _, ln := range strings.Split(q.Company, "\n") {
			if strings.TrimSpace(ln) == "" {
				continue
			}
			f.CellFormat(pageW-2*margin, 6, fit(ln, pageW-2*margin, 11), "", 1, "C", false, 0, "")
		}
		f.Ln(3)
	}

	// 项目名称（左） / 日期（右）
	half := (pageW - 2*margin) / 2
	f.SetFont("zh", "", fontSize)
	f.CellFormat(half, 8, "项目名称："+q.ProjectName, "", 0, "L", false, 0, "")
	f.CellFormat(half, 8, "日  期："+q.Date, "", 1, "R", false, 0, "")
	f.Ln(4)
}

func drawHeaderRow(f *fpdf.Fpdf) {
	f.SetFillColor(235, 240, 250)
	for _, c := range cols {
		f.CellFormat(c.w, headerH, c.title, "1", 0, "C", true, 0, "")
	}
	f.Ln(headerH)
}

func drawDataRow(f *fpdf.Fpdf, idx int, it Item, lineTotal float64) {
	row := []string{
		fmt.Sprint(idx),
		fit(it.Name, 68, fontSize),
		fit(it.Unit, 20, fontSize),
		numStr(it.Quantity),
		money(it.Price),
		money(lineTotal),
		fit(it.Remark, 60, fontSize),
	}
	for j, c := range cols {
		f.CellFormat(c.w, rowH, row[j], "1", 0, c.dAlg, false, 0, "")
	}
	f.Ln(rowH)
}

// drawTotalRow 合计行：四列与明细切分线严格对齐
// 合计=序号+项目(12+68=80) | 金额=单位+数量(20+30=50) | 合计(大写)=单价+总价(36+41=77) | 大写值=备注(60)
func drawTotalRow(f *fpdf.Fpdf, total float64) {
	f.SetFillColor(245, 247, 252)
	f.CellFormat(80, rowH, "合  计", "1", 0, "C", true, 0, "")
	f.CellFormat(50, rowH, money(total), "1", 0, "L", true, 0, "")
	f.CellFormat(77, rowH, "合计(大写)", "1", 0, "C", true, 0, "")
	// 大写金额值（fit 防溢出）
	f.CellFormat(60, rowH, fit(rmbUpper(total), 60, 7), "1", 0, "L", true, 0, "")
	f.SetFont("zh", "B", fontSize)
	f.Ln(rowH)
}

// ===== 工具函数 =====

// money 千分位金额，如 ¥1,234.50（微软雅黑含 U+00A5 ¥ 字形）
func money(v float64) string {
	return "¥" + numStr(v)
}

// numStr 千分位格式化，保留两位小数
func numStr(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%.2f", v)
	intPart, decPart := s[:len(s)-3], s[len(s)-3:]
	var b []byte
	for i := 0; i < len(intPart); i++ {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, intPart[i])
	}
	out := string(b) + decPart
	if neg {
		out = "-" + out
	}
	return out
}

// fit 按显示宽度截断文本，避免超出单元格。maxW 单位 mm。
func fit(s string, maxW, fs float64) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	maxPt := maxW / 0.3528 // mm -> pt
	r := []rune(s)
	width := 0.0
	for i, c := range r {
		w := charWidth(c, fs)
		if width+w > maxPt {
			if i == 0 {
				return string(r[:1])
			}
			return string(r[:i]) + "…"
		}
		width += w
	}
	return string(r)
}

// charWidth 估算字符宽度：CJK 全角 = fontSize，其余 ≈ fontSize*0.55
func charWidth(c rune, fs float64) float64 {
	if c >= 0x2E80 {
		return fs
	}
	return fs * 0.55
}

// rmbUpper 金额转人民币大写，如 人民币壹仟零伍元整
func rmbUpper(v float64) string {
	if v < 0 {
		return "负" + rmbUpper(-v)
	}
	digits := []string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}
	v = math.Round(v*100) / 100
	intPart := int64(v)
	dec := int64(math.Round((v - float64(intPart)) * 100))
	jiao, fen := dec/10, dec%10

	var sb strings.Builder
	sb.WriteString(upperInt(intPart, digits) + "元")
	if jiao == 0 && fen == 0 {
		sb.WriteString("整")
	} else {
		if jiao > 0 {
			sb.WriteString(digits[jiao] + "角")
		} else {
			sb.WriteString("零")
		}
		if fen > 0 {
			sb.WriteString(digits[fen] + "分")
		}
	}
	return sb.String()
}

func upperInt(n int64, digits []string) string {
	if n == 0 {
		return "零"
	}
	units := []string{"仟", "佰", "拾", ""}
	bigUnits := []string{"", "万", "亿", "兆"}
	var groups []int64
	for n > 0 {
		groups = append(groups, n%10000)
		n /= 10000
	}
	var sb strings.Builder
	for i := len(groups) - 1; i >= 0; i-- {
		g := groups[i]
		if g == 0 {
			continue
		}
		if sb.Len() > 0 && g < 1000 {
			sb.WriteString("零")
		}
		sb.WriteString(groupUpper(g, digits, units))
		sb.WriteString(bigUnits[i])
	}
	return sb.String()
}

func groupUpper(n int64, digits, units []string) string {
	pos := []int64{n / 1000 % 10, n / 100 % 10, n / 10 % 10, n % 10}
	var sb strings.Builder
	started, prevZero := false, false
	for i := 0; i < 4; i++ {
		if pos[i] == 0 {
			if started {
				prevZero = true
			}
			continue
		}
		if prevZero {
			sb.WriteString("零")
		}
		sb.WriteString(digits[pos[i]] + units[i])
		started, prevZero = true, false
	}
	return sb.String()
}
