<template>
  <div class="page">
    <header class="page-header">
      <div>
        <h1>报价单生成器</h1>
        <p class="sub">填写明细，自动计算总价，一键导出 A4 横版 PDF</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" size="large" :icon="Download" :loading="exporting" @click="exportPdf">
          导出 PDF
        </el-button>
        <el-button size="large" :icon="Upload" @click="importJson">导入 JSON</el-button>
        <el-button size="large" :icon="Document" @click="exportJson">导出 JSON</el-button>
        <el-button size="large" :icon="RefreshLeft" @click="reset">重置</el-button>
        <input ref="fileInput" type="file" accept=".json,application/json" class="hidden-file" @change="onFileChange" />
      </div>
    </header>

    <el-card shadow="never" class="sheet">
      <!-- 抬头信息：标题 + 项目名称 + 日期 + 可选的公司信息/注脚 -->
      <div class="sheet-head">
        <div class="meta-fields">
          <div class="field-item">
            <span class="field-label">标题</span>
            <el-input v-model="quote.title" placeholder="报  价  单" style="width: 220px" />
          </div>
          <div class="field-item">
            <span class="field-label">项目名称</span>
            <el-input v-model="quote.projectName" placeholder="项目名称" style="width: 220px" />
          </div>
          <div class="field-item">
            <span class="field-label">日期</span>
            <el-date-picker v-model="quote.date" type="date" value-format="YYYY-MM-DD" style="width: 220px" />
          </div>
          <div class="field-item">
            <span class="field-label">公司信息（选填）</span>
            <el-input v-model="quote.company" type="textarea" :rows="1" resize="none"
              placeholder="公司名称、联系方式等，显示在 PDF 标题下方" style="width: 360px" />
          </div>
          <div class="field-item">
            <span class="field-label">注脚（选填）</span>
            <el-input v-model="quote.footer" type="textarea" :rows="1" resize="none"
              placeholder="显示在 PDF 表格底部，支持换行" style="width: 240px" />
          </div>
        </div>
      </div>

      <!-- 明细表格 -->
      <el-table :data="quote.items" border class="items-table">
        <el-table-column label="序号" type="index" width="60" align="center" />
        <el-table-column label="项目" min-width="190">
          <template #default="{ row }">
            <el-input v-model="row.name" placeholder="项目名称" />
          </template>
        </el-table-column>
        <el-table-column label="单位" width="90">
          <template #default="{ row }">
            <el-input v-model="row.unit" placeholder="个/套/次" />
          </template>
        </el-table-column>
        <el-table-column label="数量" width="120">
          <template #default="{ row }">
            <el-input-number v-model="row.quantity" :min="0" :precision="2" :step="1" controls-position="right" style="width: 100%" />
          </template>
        </el-table-column>
        <el-table-column label="单价(元)" width="140">
          <template #default="{ row }">
            <el-input-number v-model="row.price" :min="0" :precision="2" :step="10" controls-position="right" style="width: 100%" />
          </template>
        </el-table-column>
        <el-table-column label="总价(元)" width="140" align="right">
          <template #default="{ row }">
            <span class="total-cell">{{ money(row.quantity * row.price) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="备注" min-width="170">
          <template #default="{ row }">
            <el-input v-model="row.remark" placeholder="备注说明" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="70" align="center">
          <template #default="{ $index }">
            <el-button type="danger" link :icon="Delete" @click="removeRow($index)" />
          </template>
        </el-table-column>
      </el-table>

      <!-- 底部：合计 + 操作 -->
      <div class="sheet-footer">
        <div class="grand-total">
          <span>全部总价：</span>
          <strong>{{ money(grandTotal) }}</strong>
        </div>
        <el-button type="primary" plain :icon="Plus" @click="addRow">添加项目</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Download, RefreshLeft, Delete, Plus, Upload, Document } from '@element-plus/icons-vue'

// ===== 配置（置顶） =====
const API_PDF = '/api/quote/pdf' // 后端 PDF 接口
const DEFAULT_ITEMS = 1 // 初始明细行数（用户自行添加，避免多余空行）

// ===== 数据模型 =====
function todayStr() {
  const d = new Date()
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}
function newItem() {
  return { name: '', unit: '', quantity: 1, price: 0, remark: '' }
}
function defaultQuote() {
  return {
    title: '报  价  单',
    company: '',
    projectName: '',
    date: todayStr(),
    footer: '',
    items: Array.from({ length: DEFAULT_ITEMS }, newItem)
  }
}

const quote = reactive(defaultQuote())
const exporting = ref(false)
const fileInput = ref(null) // 隐藏的 JSON 文件选择框

// ===== 计算 =====
const grandTotal = computed(() =>
  quote.items.reduce((s, it) => s + Number(it.quantity || 0) * Number(it.price || 0), 0)
)

// ===== 操作 =====
function addRow() {
  quote.items.push(newItem())
}
function removeRow(i) {
  if (quote.items.length <= 1) {
    ElMessage.warning('至少保留一项')
    return
  }
  quote.items.splice(i, 1)
}
function reset() {
  Object.assign(quote, defaultQuote())
}

// ===== 导出 PDF =====
async function exportPdf() {
  if (!quote.items.some((it) => it.name)) {
    ElMessage.warning('请至少填写一个项目名称')
    return
  }
  exporting.value = true
  try {
    const res = await fetch(API_PDF, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(quote)
    })
    if (!res.ok) {
      const text = await res.text()
      throw new Error(text || `请求失败(${res.status})`)
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `报价单-${quote.date || '未命名'}.pdf`
    a.click()
    URL.revokeObjectURL(url)
    ElMessage.success('PDF 已导出')
  } catch (e) {
    ElMessage.error('导出失败：' + e.message)
  } finally {
    exporting.value = false
  }
}

// ===== JSON 导入 / 导出 =====

// 导出当前编辑内容为可读 JSON，方便备份或手工修改后再导入
function exportJson() {
  const blob = new Blob([JSON.stringify(quote, null, 2)], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `报价单-${quote.date || '未命名'}.json`
  a.click()
  URL.revokeObjectURL(url)
  ElMessage.success('JSON 已导出')
}

function importJson() {
  fileInput.value?.click()
}

function onFileChange(e) {
  const file = e.target.files?.[0]
  e.target.value = '' // 清空 input，允许重复选择同一文件
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    try {
      applyImport(JSON.parse(reader.result))
    } catch (err) {
      ElMessage.error('JSON 解析失败：' + err.message)
    }
  }
  reader.onerror = () => ElMessage.error('文件读取失败')
  reader.readAsText(file, 'utf-8')
}

// 校验并清洗导入数据，避免脏数据破坏表单
function applyImport(data) {
  if (!data || typeof data !== 'object' || !Array.isArray(data.items)) {
    ElMessage.error('格式不正确：缺少 items 数组')
    return
  }
  const clean = {
    title: typeof data.title === 'string' && data.title ? data.title : '报  价  单',
    company: typeof data.company === 'string' ? data.company : '',
    projectName: typeof data.projectName === 'string' ? data.projectName : '',
    date: typeof data.date === 'string' && data.date ? data.date : todayStr(),
    footer: typeof data.footer === 'string' ? data.footer : '',
    items: data.items
      .filter((it) => it && typeof it === 'object')
      .map((it) => ({
        name: String(it.name ?? ''),
        unit: String(it.unit ?? ''),
        quantity: Math.max(0, Number(it.quantity) || 0),
        price: Math.max(0, Number(it.price) || 0),
        remark: String(it.remark ?? '')
      }))
  }
  if (clean.items.length === 0) {
    ElMessage.error('导入的明细为空')
    return
  }
  Object.assign(quote, clean)
  ElMessage.success('导入成功')
}

// ===== 格式化 =====
function money(v) {
  const n = Number(v || 0)
  return '¥' + n.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
</script>

<style>
body {
  margin: 0;
  background: #f2f4f8;
  font-family: 'Helvetica Neue', Arial, 'PingFang SC', 'Microsoft YaHei', sans-serif;
}
.page {
  max-width: 1100px;
  margin: 0 auto;
  padding: 24px 16px 40px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  margin-bottom: 20px;
}
.page-header h1 {
  margin: 0 0 4px;
  font-size: 26px;
  color: #1f2d3d;
}
.page-header .sub {
  margin: 0;
  color: #8a94a6;
  font-size: 13px;
}
.header-actions {
  display: flex;
  gap: 10px;
}
.hidden-file {
  display: none;
}

.sheet {
  border-radius: 10px;
}
.sheet-head {
  display: flex;
  align-items: flex-end;
  gap: 32px;
  padding: 8px 8px 0;
}
.meta-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 12px;
  align-items: flex-end;
}
.field-item {
  display: flex;
  align-items: center;
  gap: 8px;
}
.field-label {
  font-size: 14px;
  color: #5a6472;
}

.items-table {
  margin-top: 16px;
}
.items-table :deep(.el-input__wrapper),
.items-table :deep(.el-input-number) {
  width: 100%;
}
.total-cell {
  font-weight: 600;
  color: #c0392b;
}

.sheet-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 18px;
  padding: 0 8px;
}
.grand-total span {
  color: #5a6472;
  font-size: 15px;
}
.grand-total strong {
  font-size: 26px;
  color: #c0392b;
  margin: 0 10px;
}
</style>
