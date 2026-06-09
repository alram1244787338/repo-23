<template>
  <div class="packages-list-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>申报资料包列表</span>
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
        <el-table-column prop="created_at" label="创建时间" width="150">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="$router.push(`/packages/${row.id}`)">详情</el-button>
            <el-button size="small" type="primary" @click="updateStatus(row)">状态流转</el-button>
            <el-button size="small" type="danger" @click="deletePackage(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { usePackageStore } from '@/stores'
import { useFormatDate } from '@/hooks'

const packageStore = usePackageStore()
const { formatDate, formatStatus } = useFormatDate()

const packages = computed(() => packageStore.packages)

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

const updateStatus = async (pkg: any) => {
  try {
    const { value } = await ElMessageBox.prompt('请输入新状态', '状态流转', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^(draft|reviewing|submitted|completed|archived)$/,
      inputErrorMessage: '状态必须是 draft, reviewing, submitted, completed, archived'
    })
    await packageStore.updatePackage(pkg.id, { status: value })
    ElMessage.success('状态已更新')
  } catch (error) {
    ElMessage.error('更新失败')
  }
}

const deletePackage = async (pkg: any) => {
  try {
    await ElMessageBox.confirm('确认删除该申报资料包?', '删除确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await packageStore.deletePackage(pkg.id)
    ElMessage.success('已删除')
  } catch (error) {
    ElMessage.error('删除失败')
  }
}

onMounted(() => {
  packageStore.fetchPackages(50, 0)
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>