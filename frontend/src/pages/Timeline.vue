<template>
  <div class="timeline-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>差异清单追溯时间线</span>
          <el-button type="primary" size="small" @click="refreshTimeline">刷新</el-button>
        </div>
      </template>

      <el-form inline style="margin-bottom: 20px">
        <el-form-item label="实体类型">
          <el-select v-model="filterEntityType" placeholder="全部" clearable>
            <el-option label="申报资料包" value="declaration_package" />
            <el-option label="差异清单" value="discrepancy_list" />
            <el-option label="异常事件" value="exception_event" />
            <el-option label="口径说明" value="caliber_description" />
          </el-select>
        </el-form-item>
        <el-form-item label="实体ID">
          <el-input v-model="filterEntityId" placeholder="请输入ID" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="applyFilter">筛选</el-button>
        </el-form-item>
      </el-form>

      <el-timeline>
        <el-timeline-item v-for="event in timelineEvents" :key="event.id" :timestamp="formatDate(event.created_at)" placement="top">
          <el-card>
            <div class="timeline-content">
              <div class="event-header">
                <el-tag :type="getEventType(event.event_type)">{{ event.event_type }}</el-tag>
                <span class="entity-info">{{ event.entity_type }} #{{ event.entity_id }}</span>
              </div>
              <div class="event-description">{{ event.event_description }}</div>
              <div v-if="event.old_status || event.new_status" class="status-change">
                <span v-if="event.old_status">旧状态: {{ formatStatus(event.old_status) }}</span>
                <span v-if="event.new_status">新状态: {{ formatStatus(event.new_status) }}</span>
              </div>
              <div class="operator">操作人: {{ event.operator }}</div>
            </div>
          </el-card>
        </el-timeline-item>
      </el-timeline>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { dashboardApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { TimelineEvent } from '@/types'

const { formatDate, formatStatus } = useFormatDate()

const timelineEvents = ref<TimelineEvent[]>([])
const filterEntityType = ref('')
const filterEntityId = ref('')

const getEventType = (type: string) => {
  const typeMap: Record<string, any> = {
    create: 'success',
    status_change: 'warning',
    delete: 'danger',
    review: 'primary',
    close: 'info',
    assign: 'primary'
  }
  return typeMap[type] || 'info'
}

const refreshTimeline = async () => {
  try {
    const response = await dashboardApi.getTimeline()
    timelineEvents.value = response.data
    ElMessage.success('时间线已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

const applyFilter = async () => {
  try {
    const response = await dashboardApi.getTimeline(
      filterEntityType.value || undefined,
      filterEntityId.value ? parseInt(filterEntityId.value) : undefined
    )
    timelineEvents.value = response.data
    ElMessage.success('筛选完成')
  } catch (error) {
    ElMessage.error('筛选失败')
  }
}

onMounted(() => {
  refreshTimeline()
})
</script>

<style scoped>
.timeline-page {
  min-height: 500px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.timeline-content {
  padding: 10px;
}

.event-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.entity-info {
  font-size: 12px;
  color: #909399;
}

.event-description {
  font-size: 14px;
  color: #303133;
  margin-bottom: 10px;
}

.status-change {
  font-size: 12px;
  color: #606266;
  margin-bottom: 5px;
}

.status-change span {
  margin-right: 10px;
}

.operator {
  font-size: 12px;
  color: #909399;
}
</style>