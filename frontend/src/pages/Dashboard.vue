<template>
  <div class="dashboard-page">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon size="40"><Document /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats?.completeness_rate?.toFixed(1) || 0 }}%</div>
              <div class="stat-label">资料完整率</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon size="40"><CircleCheck /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats?.discrepancy_close_rate?.toFixed(1) || 0 }}%</div>
              <div class="stat-label">差异关闭率</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon size="40"><Calendar /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats?.advance_days || 0 }}天</div>
              <div class="stat-label">提交提前天数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon size="40"><Warning /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats?.pending_items || 0 }}</div>
              <div class="stat-label">待处理事项</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>申报资料包概览</span>
              <el-button type="primary" size="small" @click="$router.push('/packages/create')">创建新包</el-button>
            </div>
          </template>
          <el-table :data="packages" style="width: 100%">
            <el-table-column prop="code" label="编号" width="120" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)">{{ formatStatus(row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="owner" label="负责人" width="100" />
            <el-table-column prop="tax_period" label="申报期" width="100" />
          </el-table>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>异常事件概览</span>
              <el-button type="primary" size="small" @click="$router.push('/exceptions')">查看全部</el-button>
            </div>
          </template>
          <div class="exception-summary">
            <el-row :gutter="10">
              <el-col :span="6">
                <div class="exception-item">
                  <div class="exception-count">{{ stats?.total_exceptions || 0 }}</div>
                  <div class="exception-label">总异常数</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="exception-item">
                  <div class="exception-count high">{{ stats?.open_exceptions || 0 }}</div>
                  <div class="exception-label">开放异常</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="exception-item">
                  <div class="exception-count danger">{{ stats?.high_priority_exceptions || 0 }}</div>
                  <div class="exception-label">高优先级</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="exception-item">
                  <div class="exception-count success">{{ stats?.total_exceptions - stats?.open_exceptions || 0 }}</div>
                  <div class="exception-label">已关闭</div>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header>
            <span>业务规则说明</span>
          </template>
          <div class="rules-container">
            <el-alert type="info" :closable="false" style="margin-bottom: 10px">
              <template #title>
                <strong>规则1: 附件缺失阈值规则</strong>
              </template>
              当附件缺失出现且持续超过配置阈值时，系统必须生成高优先级异常，并禁止直接归档
            </el-alert>
            <el-alert type="info" :closable="false" style="margin-bottom: 10px">
              <template #title>
                <strong>规则2: 资料完整率计算</strong>
              </template>
              根据申报资料包状态、发票汇总完整性、收集申报附件准时情况和异常次数加权计算
            </el-alert>
            <el-alert type="info" :closable="false" style="margin-bottom: 10px">
              <template #title>
                <strong>规则3: 期间口径核对规则</strong>
              </template>
              核对期间口径完成前不能进入最终关闭状态，若存在期间错配必须先生成复核任务
            </el-alert>
            <el-alert type="info" :closable="false" style="margin-bottom: 10px">
              <template #title>
                <strong>规则4: 资源占用冲突规则</strong>
              </template>
              同一纳税期间在同一时间窗口内不能重复占用关键资源，冲突时给出替代建议
            </el-alert>
            <el-alert type="info" :closable="false">
              <template #title>
                <strong>规则5: 差异关闭率统计</strong>
              </template>
              统计页必须能解释差异关闭率变化来源，拆分为正常、异常、超时和人工调整四类
            </el-alert>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useDashboardStore, usePackageStore } from '@/stores'
import { useFormatDate } from '@/hooks'
import { Document, CircleCheck, Calendar, Warning } from '@element-plus/icons-vue'

const dashboardStore = useDashboardStore()
const packageStore = usePackageStore()
const { formatStatus } = useFormatDate()

const stats = computed(() => dashboardStore.stats)
const packages = computed(() => packageStore.packages.slice(0, 5))

const getStatusType = (status: string) => {
  const typeMap: Record<string, any> = {
    draft: 'info',
    reviewing: 'warning',
    submitted: 'primary',
    completed: 'success',
    archived: 'info'
  }
  return typeMap[status] || 'info'
}

onMounted(() => {
  dashboardStore.fetchStats()
  packageStore.fetchPackages(10, 0)
})
</script>

<style scoped>
.dashboard-page {
  padding: 0;
}

.stat-card {
  height: 120px;
}

.stat-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100%;
}

.stat-icon {
  color: #409EFF;
}

.stat-info {
  text-align: right;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 5px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.exception-summary {
  padding: 20px;
}

.exception-item {
  text-align: center;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 4px;
}

.exception-count {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
}

.exception-count.high {
  color: #E6A23C;
}

.exception-count.danger {
  color: #F56C6C;
}

.exception-count.success {
  color: #67C23A;
}

.exception-label {
  font-size: 12px;
  color: #909399;
  margin-top: 5px;
}

.rules-container {
  padding: 10px;
}
</style>