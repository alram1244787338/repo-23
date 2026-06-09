<template>
  <div class="reports-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>报表页 - 导出CSV/JSON，展示趋势、排名和闭环率</span>
          <el-button type="primary" size="small" @click="refreshStats">刷新统计</el-button>
        </div>
      </template>

      <el-row :gutter="20">
        <el-col :span="8">
          <el-card class="stat-card">
            <template #header>
              <span>差异关闭率分布</span>
            </template>
            <div v-if="closeRateBreakdown" class="breakdown-chart">
              <el-progress :percentage="closeRateBreakdown.normal_rate" color="#67C23A" :stroke-width="20">
                <span>正常 {{ closeRateBreakdown.normal }}</span>
              </el-progress>
              <el-progress :percentage="closeRateBreakdown.exception_rate" color="#E6A23C" :stroke-width="20">
                <span>异常 {{ closeRateBreakdown.exception }}</span>
              </el-progress>
              <el-progress :percentage="closeRateBreakdown.overtime_rate" color="#F56C6C" :stroke-width="20">
                <span>超时 {{ closeRateBreakdown.overtime }}</span>
              </el-progress>
              <el-progress :percentage="closeRateBreakdown.manual_adjust_rate" color="#409EFF" :stroke-width="20">
                <span>人工调整 {{ closeRateBreakdown.manual_adjust }}</span>
              </el-progress>
            </div>
          </el-card>
        </el-col>

        <el-col :span="8">
          <el-card class="stat-card">
            <template #header>
              <span>申报资料包排名</span>
            </template>
            <el-table :data="packageRanking" style="width: 100%">
              <el-table-column prop="name" label="名称" />
              <el-table-column prop="status" label="状态" width="80">
                <template #default="{ row }">
                  <el-tag :type="getStatusType(row.status)">{{ formatStatus(row.status) }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="owner" label="负责人" width="80" />
            </el-table>
          </el-card>
        </el-col>

        <el-col :span="8">
          <el-card class="stat-card">
            <template #header>
              <span>趋势统计</span>
            </template>
            <div class="trend-stats">
              <div class="trend-item">
                <span class="trend-label">本月申报包数</span>
                <span class="trend-value">{{ dashboardStats?.total_packages || 0 }}</span>
              </div>
              <div class="trend-item">
                <span class="trend-label">本月异常数</span>
                <span class="trend-value">{{ dashboardStats?.total_exceptions || 0 }}</span>
              </div>
              <div class="trend-item">
                <span class="trend-label">闭环率</span>
                <span class="trend-value">{{ dashboardStats?.discrepancy_close_rate?.toFixed(1) || 0 }}%</span>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <el-card style="margin-top: 20px">
        <template #header>
          <span>导出报表</span>
        </template>
        <el-form inline>
          <el-form-item label="导出格式">
            <el-select v-model="exportFormat" placeholder="请选择格式">
              <el-option label="CSV" value="csv" />
              <el-option label="JSON" value="json" />
            </el-select>
          </el-form-item>
          <el-form-item label="数据类型">
            <el-checkbox-group v-model="exportTypes">
              <el-checkbox label="packages">申报资料包</el-checkbox>
              <el-checkbox label="invoices">发票汇总</el-checkbox>
              <el-checkbox label="attachments">附件材料</el-checkbox>
              <el-checkbox label="exceptions">异常事件</el-checkbox>
              <el-checkbox label="discrepancies">差异清单</el-checkbox>
              <el-checkbox label="timeline">时间线</el-checkbox>
            </el-checkbox-group>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="exportReport" :loading="exportLoading">导出</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { dashboardApi, discrepancyListApi, reportApi, declarationPackageApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { DashboardStats, DiscrepancyCloseRateBreakdown, DeclarationPackage } from '@/types'

const { formatStatus } = useFormatDate()

const dashboardStats = ref<DashboardStats | null>(null)
const closeRateBreakdown = ref<DiscrepancyCloseRateBreakdown | null>(null)
const packages = ref<DeclarationPackage[]>([])
const exportFormat = ref('csv')
const exportTypes = ref(['packages', 'invoices'])
const exportLoading = ref(false)

const packageRanking = computed(() => packages.value.slice(0, 5))

const getStatusType = (status: string) => {
  const typeMap: Record<string, any> = {
    completed: 'success',
    reviewing: 'warning',
    submitted: 'primary',
    draft: 'info'
  }
  return typeMap[status] || 'info'
}

const refreshStats = async () => {
  try {
    const [statsResponse, breakdownResponse, packagesResponse] = await Promise.all([
      dashboardApi.getStats(),
      discrepancyListApi.getCloseRateBreakdown(),
      declarationPackageApi.getAll(20, 0)
    ])
    dashboardStats.value = statsResponse.data
    closeRateBreakdown.value = breakdownResponse.data
    packages.value = packagesResponse.data
    ElMessage.success('统计数据已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

const exportReport = async () => {
  if (exportTypes.value.length === 0) {
    ElMessage.warning('请选择至少一种数据类型')
    return
  }

  exportLoading.value = true
  try {
    const response = await reportApi.export({
      format: exportFormat.value as 'csv' | 'json',
      types: exportTypes.value
    })
    
    const blob = new Blob([response.data], {
      type: exportFormat.value === 'csv' ? 'text/csv' : 'application/json'
    })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `report-${Date.now()}.${exportFormat.value}`
    link.click()
    
    ElMessage.success('报表已导出')
  } catch (error) {
    ElMessage.error('导出失败')
  } finally {
    exportLoading.value = false
  }
}

onMounted(() => {
  refreshStats()
})
</script>

<style scoped>
.reports-page {
  min-height: 500px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.stat-card {
  min-height: 300px;
}

.breakdown-chart {
  padding: 20px;
}

.breakdown-chart .el-progress {
  margin-bottom: 15px;
}

.trend-stats {
  padding: 20px;
}

.trend-item {
  display: flex;
  justify-content: space-between;
  padding: 10px 0;
  border-bottom: 1px solid #e4e7ed;
}

.trend-label {
  color: #606266;
}

.trend-value {
  font-weight: bold;
  color: #303133;
}
</style>