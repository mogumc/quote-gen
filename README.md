# 报价单生成器

Go 后端 + Vue 3 + Element Plus 单页应用，自动生成 A4 横版报价单 PDF。

## 功能

- 报价单编辑：标题、**公司信息（选填）**、项目名称、日期、**注脚（选填）**
- **JSON 导入 / 导出**：导出可读 JSON 备份或手工编辑，导入自动校验并回填表单
- 表格明细：项目 / 单位 / 数量 / 单价 / **总价（自动）** / 备注
- **全部总价（自动计算）**，金额大写显示在合计行备注列
- 一键导出 **A4 横版** PDF（微软雅黑字体、分页、页脚页码）
- 未填写项目名的空行自动过滤
- 单文件部署：前端 `vite build` 产物与 `fonts/` 字体均通过 `go:embed` 嵌入 Go 二进制

## 目录结构

```
quote-gen/
├── main.go                 # HTTP 服务入口
├── fonts.go                # go:embed 内嵌字体（msyh.ttf / msyhbd.ttf）
├── internal/pdf/pdf.go     # A4 横版 PDF 生成 (gofpdf)
├── web/                    # 前端 (Vite + Vue 3 + Element Plus)
│   ├── src/App.vue         # 编辑页主组件
│   └── vite.config.js
├── go.mod
└── quote-gen.exe           # 编译产物（含前端与字体，单文件可拷贝运行）
```

## 开发运行

```bash
# 前端开发（端口 5173，自动代理 /api 到 8080）
cd web && npm install && npm run dev

# Go 后端（端口 8080）
go run .

# 浏览器访问
http://localhost:5173   # 开发态
http://localhost:8080   # 生产构建
```

## 生产构建（单文件部署）

```bash
cd web && npm run build   # 产物输出到 web/dist
cd .. && go build -o quote-gen.exe .
./quote-gen.exe           # http://localhost:8080
```

## API

`POST /api/quote/pdf`  Content-Type: application/json

请求体：

```json
{
  "title": "报  价  单",
  "company": "XX 科技有限公司（选填，显示在标题下方，支持换行）",
  "projectName": "XX 项目",
  "date": "2026-08-25",
  "footer": "本报价有效期 30 天（选填，显示在每页底部）",
  "items": [
    { "name": "项目", "unit": "个", "quantity": 1, "price": 100, "remark": "备注" }
  ]
}
```

返回：`application/pdf`，A4 横向（297×210mm），自动计算每行总价与全部总价，金额大写显示在合计行备注列。`company`（公司信息）与 `footer`（注脚）均为可选字段，留空则不渲染对应区域。

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `8080` | HTTP 监听端口 |

## 中文字体

统一使用**微软雅黑**（`fonts/msyh.ttf` 正体 + `fonts/msyhbd.ttf` 粗体，由系统 TTC 提取）。gofpdf 仅支持 TTF，两字通过 `go:embed` 嵌入二进制，运行时从字节直接注册，**无需随 exe 拷贝 fonts/ 目录**，真正做到单文件部署。
