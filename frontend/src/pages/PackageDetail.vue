<template>
  <div class="package-detail-page">
    <el-card v-if="package">
      <template #header>
        <div class="card-header">
          <span>申报资料包详情 - {{ package.code }}</span>
          <el-button type="primary" size="small" @click="$router.push('/packages')">返回列表</el-button>
        </div>
      </template>

      <el-descriptions :column="2" border>
        <el-descriptions-item label="编号">{{ package.code }}</el-descriptions-item>
        <el-descriptions-item label="名称">{{ package.name }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(package.status)">{{ formatStatus(package.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="负责人">{{ package.owner }}</el-descriptions-item>
        <el-descriptions-item label="申报期">{{ package.tax_period }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDate(package.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ formatDate(package.updated_at) }}</el-descriptions-item>
        <el-descriptions-item label="备注">{{ package.remark }}</el-descriptions-item>
      </el-descriptions>

      <el-card style="margin-top: 20px">
        <template #header>
          <span>资料完整率</span>
        </template>
        <el-progress :percentage="completenessRate" :color="getCompletenessColor(completenessRate)" />
        <el-alert type="info" :closable="false" style="margin-top: 10px">
          <template #title>
            <strong>完整率计算规则</strong>
          </template>
          根据申报资料包状态(30%)、发票汇总完整性(25%)、附件准时情况(25%)、异常次数(20%)加权计算
        </el-alert>
      </el-card>

      <el-card style="margin-top: 20px">
        <template #header>
          <span>关联发票汇总</span>
        </template>
        <el-table :data="invoices" style="width: 100%">
          <el-table-column prop="code" label="编号" width="120" />
          <el-table-column prop="name" label="名称" />
          <el-table-column prop="output_summary" label="销项汇总" width="150" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag>{{ formatStatus(row.status) }}</el-tag>
            </template>
          </el-table-column>
        </el-table>
      </el-card>

      <el-card style="margin-top: 20px">
        <template #header>
          <span>关联附件材料</span>
        </template>
        <el-table :data="attachments" style="width: 100%">
          <el-table-column prop="code" label="编号" width="120" />
          <el-table-column prop="name" label="名称" />
          <el-table-column prop="is_missing" label="是否缺失" width="100">
            <template #default="{ row }">
              <el-tag :type="row.is_missing ? 'danger' : 'success'">{{ row.is_missing ? '缺失' : '正常' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="missing_days" label="缺失天数" width="100" />
        </el-table>
      </el-card>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { usePackageStore } from '@/stores'
import { invoiceSummaryApi, attachmentApi, dashboardApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { InvoiceSummary, Attachment } from '@/types'

const route = useRoute()
const packageStore = usePackageStore()
const { formatDate, formatStatus } = useFormatDate()

const invoices = ref<InvoiceSummary[]>([])
const attachments = ref<Attachment[]>([])
const completenessRate = ref(0)

const package = computed(() => packageStore.currentPackage)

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

const getCompletenessColor = (rate: number) => {
  if (rate >= 80) return '#67C23A'
  if (rate >= 60) return '#E6A23C'
  return '#F56C6C'
}

onMounted(async () => {
  const id = parseInt(route.params.id as string)
  await packageStore.fetchPackageById(id)
  
  try {
    const [invoicesResponse, attachmentsResponse, completenessResponse] = await Promise.all([
      invoiceSummaryApi.getByPackageId(id),
      attachmentApi.getByPackageId(id),
      dashboardApi.getCompletenessRate(id)
    ])
    invoices.value = invoicesResponse.data
    attachments.value = attachmentsResponse.data
    completenessRate.value = completenessResponse.data.completeness_rate
  } catch (error) {
    console.error('Failed to load related data')
  }
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>