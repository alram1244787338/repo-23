<template>
  <div class="caliber-board-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>核对期间口径协作看板</span>
          <el-button type="primary" size="small" @click="refreshBoard">刷新</el-button>
        </div>
      </template>

      <div class="kanban-container">
        <el-row :gutter="20">
          <el-col :span="6">
            <div class="kanban-column">
              <div class="column-header">
                <el-tag type="info">草稿</el-tag>
                <span class="count">{{ draftItems.length }}</span>
              </div>
              <div class="column-content">
                <div v-for="item in draftItems" :key="item.id" class="kanban-card" draggable="true" @dragstart="dragStart(item)" @dragend="dragEnd">
                  <div class="card-title">{{ item.name }}</div>
                  <div class="card-info">
                    <span>负责人: {{ item.owner }}</span>
                  </div>
                  <div class="card-actions">
                    <el-button size="small" @click="moveToReviewing(item)">移至复核</el-button>
                  </div>
                </div>
              </div>
            </div>
          </el-col>

          <el-col :span="6">
            <div class="kanban-column" @drop="drop('reviewing')" @dragover.prevent>
              <div class="column-header">
                <el-tag type="warning">复核中</el-tag>
                <span class="count">{{ reviewingItems.length }}</span>
              </div>
              <div class="column-content">
                <div v-for="item in reviewingItems" :key="item.id" class="kanban-card" draggable="true" @dragstart="dragStart(item)" @dragend="dragEnd">
                  <div class="card-title">{{ item.name }}</div>
                  <div class="card-info">
                    <span>负责人: {{ item.owner }}</span>
                  </div>
                  <div class="card-actions">
                    <el-button size="small" @click="moveToCompleted(item)">移至完成</el-button>
                  </div>
                </div>
              </div>
            </div>
          </el-col>

          <el-col :span="6">
            <div class="kanban-column" @drop="drop('completed')" @dragover.prevent>
              <div class="column-header">
                <el-tag type="success">已完成</el-tag>
                <span class="count">{{ completedItems.length }}</span>
              </div>
              <div class="column-content">
                <div v-for="item in completedItems" :key="item.id" class="kanban-card">
                  <div class="card-title">{{ item.name }}</div>
                  <div class="card-info">
                    <span>负责人: {{ item.owner }}</span>
                  </div>
                </div>
              </div>
            </div>
          </el-col>

          <el-col :span="6">
            <div class="kanban-column">
              <div class="column-header">
                <el-tag type="danger">异常</el-tag>
                <span class="count">{{ exceptionItems.length }}</span>
              </div>
              <div class="column-content">
                <div v-for="item in exceptionItems" :key="item.id" class="kanban-card exception">
                  <div class="card-title">{{ item.name }}</div>
                  <div class="card-info">
                    <span>异常类型: {{ formatExceptionType(item.exception_type) }}</span>
                  </div>
                  <div class="card-info">
                    <span>优先级: {{ formatPriority(item.priority) }}</span>
                  </div>
                  <div class="card-actions">
                    <el-button size="small" type="danger" @click="handleException(item)">处理异常</el-button>
                  </div>
                </div>
              </div>
            </div>
          </el-col>
        </el-row>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { caliberDescriptionApi, exceptionEventApi } from '@/api'
import { useFormatDate } from '@/hooks'
import type { CaliberDescription, ExceptionEvent } from '@/types'

const { formatExceptionType, formatPriority } = useFormatDate()

const calibers = ref<CaliberDescription[]>([])
const exceptions = ref<ExceptionEvent[]>([])
const draggedItem = ref<CaliberDescription | null>(null)

const draftItems = computed(() => calibers.value.filter(c => c.status === 'draft'))
const reviewingItems = computed(() => calibers.value.filter(c => c.status === 'reviewing'))
const completedItems = computed(() => calibers.value.filter(c => c.status === 'completed'))
const exceptionItems = computed(() => exceptions.value.filter(e => e.status === 'open'))

const refreshBoard = async () => {
  try {
    const [caliberResponse, exceptionResponse] = await Promise.all([
      caliberDescriptionApi.getAll(100, 0),
      exceptionEventApi.getOpenExceptions(100, 0)
    ])
    calibers.value = caliberResponse.data
    exceptions.value = exceptionResponse.data
    ElMessage.success('看板数据已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

const dragStart = (item: CaliberDescription) => {
  draggedItem.value = item
}

const dragEnd = () => {
  draggedItem.value = null
}

const drop = async (status: string) => {
  if (!draggedItem.value) return
  
  try {
    await caliberDescriptionApi.update(draggedItem.value.id, { status })
    draggedItem.value.status = status
    ElMessage.success('状态已更新')
  } catch (error) {
    ElMessage.error('更新失败')
  }
}

const moveToReviewing = async (item: CaliberDescription) => {
  try {
    await caliberDescriptionApi.update(item.id, { status: 'reviewing' })
    item.status = 'reviewing'
    ElMessage.success('已移至复核中')
  } catch (error) {
    ElMessage.error('移动失败')
  }
}

const moveToCompleted = async (item: CaliberDescription) => {
  try {
    await caliberDescriptionApi.update(item.id, { status: 'completed' })
    item.status = 'completed'
    ElMessage.success('已完成核对')
  } catch (error) {
    ElMessage.error('移动失败')
  }
}

const handleException = (item: ExceptionEvent) => {
  ElMessage.info(`处理异常: ${item.name}`)
}

onMounted(() => {
  refreshBoard()
})
</script>

<style scoped>
.caliber-board-page {
  min-height: 600px;
}

.kanban-container {
  min-height: 500px;
}

.kanban-column {
  background: #f5f7fa;
  border-radius: 4px;
  padding: 10px;
  min-height: 400px;
}

.column-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border-bottom: 1px solid #e4e7ed;
}

.count {
  font-size: 16px;
  font-weight: bold;
  color: #606266;
}

.column-content {
  padding: 10px;
}

.kanban-card {
  background: #fff;
  border-radius: 4px;
  padding: 15px;
  margin-bottom: 10px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  cursor: move;
}

.kanban-card.exception {
  background: #fef0f0;
  border: 1px solid #fbc4c4;
}

.card-title {
  font-size: 14px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 10px;
}

.card-info {
  font-size: 12px;
  color: #909399;
  margin-bottom: 5px;
}

.card-actions {
  margin-top: 10px;
}
</style>