<template>
  <div class="priority-tag">
    <el-tag :type="type">{{ text }}</el-tag>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  priority: string
}>()

const priorityTextMap: Record<string, string> = {
  high: '高',
  medium: '中',
  low: '低'
}

const priorityTypeMap: Record<string, string> = {
  high: 'danger',
  medium: 'warning',
  low: 'success'
}

const text = computed(() => priorityTextMap[props.priority] || props.priority)
const type = computed(() => priorityTypeMap[props.priority] || 'info')
</script>