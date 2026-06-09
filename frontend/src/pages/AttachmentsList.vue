<template>
  <div class="attachments-list-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>附件材料列表</span>
          <el-button type="primary" size="small" @click="refreshAttachments">刷新</el-button>
        </div>
      </template>

      <el-table :data="attachments" style="width: 100%">
        <el-table-column prop="code" label="编号" width="120" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ formatStatus(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="owner" label="负责人" width="100" />
        <el-table-column prop="tax_period" label="纳税期间" width="100" />
        <el-table-column prop="is_missing" label="是否缺失" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_missing ? 'danger' : 'success'">{{ row.is_missing ? '缺失' : '正常' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="missing_days" label="缺失天数" width="100">
          <template #default="{ row }">
            <span v-if="row.is_missing">{{ row.missing_days }}天</span>
            <span v-else>-</span>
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
import { attachmentApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { Attachment } from '@/types'

const { formatDate, formatStatus } = useFormatDate()

const attachments = ref<Attachment[]>([])

const getStatusType = (status: string) => {
  const typeMap: Record<string, any> = {
    pending: 'warning',
    uploaded: 'primary',
    verified: 'success'
  }
  return typeMap[status] || 'info'
}

const refreshAttachments = async () => {
  try {
    const response = await attachmentApi.getAll(50, 0)
    attachments.value = response.data
    ElMessage.success('附件材料列表已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

onMounted(() => {
  refreshAttachments()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>