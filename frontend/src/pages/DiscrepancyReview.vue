<template>
  <div class="discrepancy-review-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>标记差异说明复核页</span>
          <el-button type="primary" size="small" @click="refreshList">刷新</el-button>
        </div>
      </template>

      <el-table :data="discrepancies" style="width: 100%">
        <el-table-column prop="code" label="编号" width="120" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ formatStatus(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="owner" label="负责人" width="100" />
        <el-table-column prop="risk_score" label="风险分" width="100">
          <template #default="{ row }">
            <span v-if="row.risk_score">{{ row.risk_score.toFixed(1) }}</span>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="reviewDiscrepancy(row)">复核</el-button>
            <el-button size="small" @click="showDetail(row)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="reviewDialogVisible" title="差异复核 - 风险计算" width="600px">
      <div v-if="riskResult" class="risk-result">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="风险分">
            <el-progress :percentage="riskResult.risk_score" :color="getRiskColor(riskResult.risk_level)" />
          </el-descriptions-item>
          <el-descriptions-item label="风险等级">
            <el-tag :type="getRiskTagType(riskResult.risk_level)">{{ riskResult.risk_level }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="风险解释">{{ riskResult.risk_explanation }}</el-descriptions-item>
          <el-descriptions-item label="建议">
            <ul>
              <li v-for="rec in riskResult.recommendations" :key="rec">{{ rec }}</li>
            </ul>
          </el-descriptions-item>
        </el-descriptions>

        <el-alert type="info" :closable="false" style="margin-top: 20px">
          <template #title>
            <strong>业务规则说明</strong>
          </template>
          风险分计算规则: 基于附件缺失率(30%)、附件数量(20%)、差异状态(25%)、口径说明配置(10%)等加权计算
        </el-alert>
      </div>
      <template #footer>
        <el-button @click="reviewDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailDialogVisible" title="差异清单详情" width="500px">
      <el-descriptions v-if="currentDiscrepancy" :column="1" border>
        <el-descriptions-item label="编号">{{ currentDiscrepancy.code }}</el-descriptions-item>
        <el-descriptions-item label="名称">{{ currentDiscrepancy.name }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ formatStatus(currentDiscrepancy.status) }}</el-descriptions-item>
        <el-descriptions-item label="负责人">{{ currentDiscrepancy.owner }}</el-descriptions-item>
        <el-descriptions-item label="附件包">{{ currentDiscrepancy.attachment_package }}</el-descriptions-item>
        <el-descriptions-item label="备注">{{ currentDiscrepancy.remark }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { discrepancyListApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { DiscrepancyList, RiskScoreResult } from '@/types'

const { formatStatus } = useFormatDate()

const discrepancies = ref<DiscrepancyList[]>([])
const reviewDialogVisible = ref(false)
const detailDialogVisible = ref(false)
const currentDiscrepancy = ref<DiscrepancyList | null>(null)
const riskResult = ref<RiskScoreResult | null>(null)

const getStatusType = (status: string) => {
  const typeMap: Record<string, any> = {
    open: 'danger',
    pending: 'warning',
    closed_normal: 'success',
    closed_exception: 'info',
    closed_overtime: 'warning',
    closed_manual: 'primary'
  }
  return typeMap[status] || 'info'
}

const getRiskColor = (level: string) => {
  const colorMap: Record<string, string> = {
    low: '#67C23A',
    medium: '#E6A23C',
    high: '#F56C6C'
  }
  return colorMap[level] || '#409EFF'
}

const getRiskTagType = (level: string) => {
  const typeMap: Record<string, any> = {
    low: 'success',
    medium: 'warning',
    high: 'danger'
  }
  return typeMap[level] || 'info'
}

const refreshList = async () => {
  try {
    const response = await discrepancyListApi.getAll(50, 0)
    discrepancies.value = response.data
    ElMessage.success('列表已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

const reviewDiscrepancy = async (item: DiscrepancyList) => {
  currentDiscrepancy.value = item
  try {
    const response = await discrepancyListApi.review(item.id, '系统复核员')
    riskResult.value = response.data
    reviewDialogVisible.value = true
    ElMessage.success('风险计算完成')
  } catch (error) {
    ElMessage.error('复核失败')
  }
}

const showDetail = (item: DiscrepancyList) => {
  currentDiscrepancy.value = item
  detailDialogVisible.value = true
}

onMounted(() => {
  refreshList()
})
</script>

<style scoped>
.discrepancy-review-page {
  min-height: 500px;
}

.risk-result {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>