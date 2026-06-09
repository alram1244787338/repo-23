<template>
  <div class="exception-type-tag">
    <el-tag :type="type">{{ text }}</el-tag>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  type: string
}>()

const exceptionTypeTextMap: Record<string, string> = {
  attachment_missing: '附件缺失',
  period_mismatch: '期间错配',
  caliber_conflict: '口径冲突',
  data_error: '数据错误'
}

const exceptionTypeTagMap: Record<string, string> = {
  attachment_missing: 'danger',
  period_mismatch: 'warning',
  caliber_conflict: 'primary',
  data_error: 'info'
}

const text = computed(() => exceptionTypeTextMap[props.type] || props.type)
const type = computed(() => exceptionTypeTagMap[props.type] || 'info')
</script>