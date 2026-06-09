<template>
  <div class="config-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>配置页 - 维护阈值、评分权重、状态机</span>
          <el-button type="primary" size="small" @click="refreshConfigs">刷新</el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="阈值配置" name="threshold">
          <el-table :data="thresholdConfigs" style="width: 100%">
            <el-table-column prop="key" label="配置键" />
            <el-table-column prop="value" label="配置值" width="150">
              <template #default="{ row }">
                <el-input-number v-model="row.value" size="small" :min="0" />
              </template>
            </el-table-column>
            <el-table-column prop="description" label="描述" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button size="small" type="primary" @click="updateConfig(row)">保存</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="评分权重" name="weight">
          <el-table :data="weightConfigs" style="width: 100%">
            <el-table-column prop="key" label="配置键" />
            <el-table-column prop="value" label="权重值" width="150">
              <template #default="{ row }">
                <el-slider v-model="row.value" :min="0" :max="1" :step="0.05" show-input />
              </template>
            </el-table-column>
            <el-table-column prop="description" label="描述" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button size="small" type="primary" @click="updateConfig(row)">保存</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="风险阈值" name="risk">
          <el-table :data="riskConfigs" style="width: 100%">
            <el-table-column prop="key" label="配置键" />
            <el-table-column prop="value" label="阈值" width="150">
              <template #default="{ row }">
                <el-input-number v-model="row.value" size="small" :min="0" :max="100" />
              </template>
            </el-table-column>
            <el-table-column prop="description" label="描述" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button size="small" type="primary" @click="updateConfig(row)">保存</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="状态机" name="status">
          <div class="status-machine">
            <el-alert type="info" :closable="false" style="margin-bottom: 20px">
              <template #title>
                <strong>申报资料包状态流转</strong>
              </template>
              draft → reviewing → submitted → completed → archived
            </el-alert>
            <el-alert type="info" :closable="false" style="margin-bottom: 20px">
              <template #title>
                <strong>差异清单状态流转</strong>
              </template>
              open → pending → closed_normal / closed_exception / closed_overtime / closed_manual
            </el-alert>
            <el-alert type="info" :closable="false" style="margin-bottom: 20px">
              <template #title>
                <strong>异常事件状态流转</strong>
              </template>
              open → assigned → closed
            </el-alert>
            <el-alert type="info" :closable="false">
              <template #title>
                <strong>口径说明状态流转</strong>
              </template>
              draft → reviewing → completed
            </el-alert>
          </div>
        </el-tab-pane>

        <el-tab-pane label="Seed数据" name="seed">
          <div class="seed-section">
            <el-descriptions title="Seed数据说明" :column="1" border>
              <el-descriptions-item label="申报资料包">10条数据，覆盖draft、reviewing、submitted、completed、archived状态</el-descriptions-item>
              <el-descriptions-item label="发票汇总">8条数据，覆盖pending、processing、completed状态</el-descriptions-item>
              <el-descriptions-item label="纳税期间">6条数据，覆盖active、occupied、closed状态</el-descriptions-item>
              <el-descriptions-item label="口径说明">5条数据，覆盖draft、reviewing、completed状态</el-descriptions-item>
              <el-descriptions-item label="差异清单">8条数据，覆盖open、pending、closed_normal等状态</el-descriptions-item>
              <el-descriptions-item label="附件材料">10条数据，包含缺失和非缺失场景</el-descriptions-item>
              <el-descriptions-item label="提交记录">6条数据，覆盖pending、submitted、confirmed状态</el-descriptions-item>
              <el-descriptions-item label="处理记录">6条数据，覆盖pending、processing、completed状态</el-descriptions-item>
              <el-descriptions-item label="异常事件">10条数据，覆盖open、assigned、closed状态</el-descriptions-item>
            </el-descriptions>
            <el-button type="primary" style="margin-top: 20px" @click="resetSeed">重置Seed数据</el-button>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { configApi } from '@/api'
import type { Config } from '@/types'

const configs = ref<Config[]>([])
const activeTab = ref('threshold')

const thresholdConfigs = computed(() => 
  configs.value.filter(c => c.key.includes('threshold'))
)

const weightConfigs = computed(() => 
  configs.value.filter(c => c.key.includes('weight'))
)

const riskConfigs = computed(() => 
  configs.value.filter(c => c.key.includes('risk'))
)

const refreshConfigs = async () => {
  try {
    const response = await configApi.getAll()
    configs.value = response.data.map(c => ({
      ...c,
      value: parseFloat(c.value) || c.value
    }))
    ElMessage.success('配置已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

const updateConfig = async (config: any) => {
  try {
    await configApi.upsert(config.key, config.value.toString(), config.description)
    ElMessage.success('配置已保存')
  } catch (error) {
    ElMessage.error('保存失败')
  }
}

const resetSeed = () => {
  ElMessage.info('Seed数据重置需要后端执行')
}

onMounted(() => {
  refreshConfigs()
})
</script>

<style scoped>
.config-page {
  min-height: 500px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-machine {
  padding: 20px;
}

.seed-section {
  padding: 20px;
}
</style>