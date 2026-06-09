<template>
  <div class="status-tag">
    <el-tag :type="type" :color="color">{{ text }}</el-tag>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getStatusColor } from '@/utils'

const props = defineProps<{
  status: string
}>()

const statusTextMap: Record<string, string> = {
  draft: '草稿',
  reviewing: '复核中',
  submitted: '已提交',
  completed: '已完成',
  archived: '已归档',
  pending: '待处理',
  processing: '处理中',
  open: '开放',
  closed: '已关闭',
  assigned: '已分派',
  active: '活跃',
  occupied: '占用'
}

const statusTypeMap: Record<string, string> = {
  draft: 'info',
  reviewing: 'warning',
  submitted: 'primary',
  completed: 'success',
  archived: 'info',
  pending: 'warning',
  processing: 'primary',
  open: 'danger',
  closed: 'success',
  assigned: 'primary',
  active: 'success',
  occupied: 'warning'
}

const text = computed(() => statusTextMap[props.status] || props.status)
const type = computed(() => statusTypeMap[props.status] || 'info')
const color = computed(() => getStatusColor(props.status))
</script>