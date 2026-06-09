<template>
  <div class="invoices-list-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>发票汇总列表</span>
          <el-button type="primary" size="small" @click="refreshInvoices">刷新</el-button>
        </div>
      </template>

      <el-table :data="invoices" style="width: 100%">
        <el-table-column prop="code" label="编号" width="120" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ formatStatus(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="owner" label="负责人" width="100" />
        <el-table-column prop="output_summary" label="销项汇总" width="150">
          <template #default="{ row }">
            {{ row.output_summary.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="150">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { invoiceSummaryApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { InvoiceSummary } from '@/types'

const { formatDate, formatStatus } = useFormatDate()

const invoices = ref<InvoiceSummary[]>([])

const getStatusType = (status: string) => {
  const typeMap: Record<string, any> = {
    pending: 'warning',
    processing: 'primary',
    completed: 'success'
  }
  return typeMap[status] || 'info'
}

const refreshInvoices = async () => {
  try {
    const response = await invoiceSummaryApi.getAll(50, 0)
    invoices.value = response.data
    ElMessage.success('发票汇总列表已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

onMounted(() => {
  refreshInvoices()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>