<template>
  <div class="exceptions-center-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>附件缺失与期间错配异常中心</span>
          <el-button type="primary" size="small" @click="refreshExceptions">刷新</el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="开放异常" name="open">
          <el-table :data="openExceptions" style="width: 100%">
            <el-table-column prop="code" label="编号" width="120" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="exception_type" label="异常类型" width="120">
              <template #default="{ row }">
                <el-tag :type="getExceptionType(row.exception_type)">{{ formatExceptionType(row.exception_type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="priority" label="优先级" width="80">
              <template #default="{ row }">
                <el-tag :type="getPriorityType(row.priority)">{{ formatPriority(row.priority) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="assigned_to" label="分派人" width="100" />
            <el-table-column prop="created_at" label="创建时间" width="150">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="250">
              <template #default="{ row }">
                <el-button size="small" type="primary" @click="assignException(row)">分派</el-button>
                <el-button size="small" @click="addRemark(row)">备注</el-button>
                <el-button size="small" type="success" @click="closeException(row)">关闭</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="已关闭异常" name="closed">
          <el-table :data="closedExceptions" style="width: 100%">
            <el-table-column prop="code" label="编号" width="120" />
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="exception_type" label="异常类型" width="120">
              <template #default="{ row }">
                <el-tag :type="getExceptionType(row.exception_type)">{{ formatExceptionType(row.exception_type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="close_reason" label="关闭原因" />
            <el-table-column prop="closed_at" label="关闭时间" width="150">
              <template #default="{ row }">
                {{ formatDate(row.closed_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button size="small" @click="reviewException(row)">复盘</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <el-dialog v-model="assignDialogVisible" title="分派异常" width="400px">
      <el-form label-width="80px">
        <el-form-item label="分派给">
          <el-select v-model="assignForm.assigned_to" placeholder="请选择分派人">
            <el-option label="张税务" value="张税务" />
            <el-option label="李财务" value="李财务" />
            <el-option label="王复核" value="王复核" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="assignDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitAssign">确认分派</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="closeDialogVisible" title="关闭异常" width="400px">
      <el-form label-width="80px">
        <el-form-item label="关闭原因">
          <el-input v-model="closeForm.close_reason" type="textarea" placeholder="请输入关闭原因" />
        </el-form-item>
        <el-form-item label="关闭人">
          <el-input v-model="closeForm.closed_by" placeholder="请输入关闭人" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDialogVisible = false">取消</el-button>
        <el-button type="success" @click="submitClose">确认关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { exceptionEventApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { ExceptionEvent } from '@/types'

const { formatDate, formatExceptionType, formatPriority } = useFormatDate()

const exceptions = ref<ExceptionEvent[]>([])
const activeTab = ref('open')
const assignDialogVisible = ref(false)
const closeDialogVisible = ref(false)
const currentException = ref<ExceptionEvent | null>(null)

const assignForm = ref({
  assigned_to: ''
})

const closeForm = ref({
  close_reason: '',
  closed_by: ''
})

const openExceptions = computed(() => exceptions.value.filter(e => e.status === 'open'))
const closedExceptions = computed(() => exceptions.value.filter(e => e.status === 'closed'))

const getExceptionType = (type: string) => {
  const typeMap: Record<string, any> = {
    attachment_missing: 'danger',
    period_mismatch: 'warning',
    caliber_conflict: 'primary',
    data_error: 'info'
  }
  return typeMap[type] || 'info'
}

const getPriorityType = (priority: string) => {
  const typeMap: Record<string, any> = {
    high: 'danger',
    medium: 'warning',
    low: 'success'
  }
  return typeMap[priority] || 'info'
}

const refreshExceptions = async () => {
  try {
    const response = await exceptionEventApi.getAll(100, 0)
    exceptions.value = response.data
    ElMessage.success('异常列表已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

const assignException = (item: ExceptionEvent) => {
  currentException.value = item
  assignForm.value.assigned_to = item.assigned_to || ''
  assignDialogVisible.value = true
}

const submitAssign = async () => {
  if (!currentException.value) return
  try {
    await exceptionEventApi.assign(currentException.value.id, assignForm.value.assigned_to)
    currentException.value.assigned_to = assignForm.value.assigned_to
    assignDialogVisible.value = false
    ElMessage.success('分派成功')
  } catch (error) {
    ElMessage.error('分派失败')
  }
}

const addRemark = (item: ExceptionEvent) => {
  ElMessage.info(`添加备注: ${item.name}`)
}

const closeException = (item: ExceptionEvent) => {
  currentException.value = item
  closeForm.value.close_reason = ''
  closeForm.value.closed_by = ''
  closeDialogVisible.value = true
}

const submitClose = async () => {
  if (!currentException.value) return
  try {
    await exceptionEventApi.close(currentException.value.id, {
      close_reason: closeForm.value.close_reason,
      closed_by: closeForm.value.closed_by
    })
    currentException.value.status = 'closed'
    currentException.value.close_reason = closeForm.value.close_reason
    closeDialogVisible.value = false
    ElMessage.success('异常已关闭')
  } catch (error) {
    ElMessage.error('关闭失败')
  }
}

const reviewException = (item: ExceptionEvent) => {
  ElMessage.info(`复盘异常: ${item.name}`)
}

onMounted(() => {
  refreshExceptions()
})
</script>

<style scoped>
.exceptions-center-page {
  min-height: 500px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>