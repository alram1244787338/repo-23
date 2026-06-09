<template>
  <div class="packages-create-page">
    <el-card>
      <template #header>
        <span>收集申报附件 - 创建申报资料包</span>
      </template>
      
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="基本信息" description="录入申报资料包基本信息" />
        <el-step title="发票汇总" description="录入销项汇总数据" />
        <el-step title="纳税期间" description="设置进项清单和纳税期间" />
        <el-step title="确认提交" description="确认并提交申报资料包" />
      </el-steps>

      <div class="step-content" style="margin-top: 30px">
        <el-form v-if="currentStep === 0" :model="formData" label-width="120px">
          <el-form-item label="编号">
            <el-input v-model="formData.code" placeholder="自动生成" disabled />
          </el-form-item>
          <el-form-item label="名称" required>
            <el-input v-model="formData.name" placeholder="请输入申报资料包名称" />
          </el-form-item>
          <el-form-item label="负责人" required>
            <el-select v-model="formData.owner" placeholder="请选择负责人">
              <el-option label="张税务" value="张税务" />
              <el-option label="李财务" value="李财务" />
              <el-option label="王复核" value="王复核" />
              <el-option label="赵专员" value="赵专员" />
              <el-option label="陈共享" value="陈共享" />
            </el-select>
          </el-form-item>
          <el-form-item label="申报期" required>
            <el-date-picker v-model="formData.tax_period" type="month" placeholder="选择申报期" format="YYYY-MM" value-format="YYYY-MM" />
          </el-form-item>
          <el-form-item label="备注">
            <el-input v-model="formData.remark" type="textarea" placeholder="请输入备注信息" />
          </el-form-item>
        </el-form>

        <el-form v-if="currentStep === 1" :model="invoiceData" label-width="120px">
          <el-form-item label="发票编号">
            <el-input v-model="invoiceData.code" placeholder="自动生成" disabled />
          </el-form-item>
          <el-form-item label="发票名称" required>
            <el-input v-model="invoiceData.name" placeholder="请输入发票汇总名称" />
          </el-form-item>
          <el-form-item label="销项汇总" required>
            <el-input-number v-model="invoiceData.output_summary" :precision="2" :min="0" placeholder="请输入销项汇总金额" />
          </el-form-item>
          <el-form-item label="负责人">
            <el-select v-model="invoiceData.owner" placeholder="请选择负责人">
              <el-option label="张税务" value="张税务" />
              <el-option label="李财务" value="李财务" />
              <el-option label="王复核" value="王复核" />
            </el-select>
          </el-form-item>
        </el-form>

        <el-form v-if="currentStep === 2" :model="taxPeriodData" label-width="120px">
          <el-form-item label="期间编号">
            <el-input v-model="taxPeriodData.code" placeholder="自动生成" disabled />
          </el-form-item>
          <el-form-item label="期间名称" required>
            <el-input v-model="taxPeriodData.name" placeholder="请输入纳税期间名称" />
          </el-form-item>
          <el-form-item label="进项清单">
            <el-input v-model="taxPeriodData.input_list" type="textarea" placeholder="请输入进项清单" />
          </el-form-item>
          <el-form-item label="负责人">
            <el-select v-model="taxPeriodData.owner" placeholder="请选择负责人">
              <el-option label="张税务" value="张税务" />
              <el-option label="李财务" value="李财务" />
              <el-option label="王复核" value="王复核" />
            </el-select>
          </el-form-item>
        </el-form>

        <div v-if="currentStep === 3" class="confirm-step">
          <el-descriptions title="申报资料包确认信息" :column="2" border>
            <el-descriptions-item label="编号">{{ formData.code }}</el-descriptions-item>
            <el-descriptions-item label="名称">{{ formData.name }}</el-descriptions-item>
            <el-descriptions-item label="负责人">{{ formData.owner }}</el-descriptions-item>
            <el-descriptions-item label="申报期">{{ formData.tax_period }}</el-descriptions-item>
            <el-descriptions-item label="销项汇总">{{ invoiceData.output_summary }}</el-descriptions-item>
            <el-descriptions-item label="纳税期间">{{ taxPeriodData.name }}</el-descriptions-item>
          </el-descriptions>
        </div>
      </div>

      <div class="step-actions" style="margin-top: 30px; text-align: center">
        <el-button v-if="currentStep > 0" @click="prevStep">上一步</el-button>
        <el-button v-if="currentStep < 3" type="primary" @click="nextStep">下一步</el-button>
        <el-button v-if="currentStep === 3" type="success" @click="submitForm" :loading="loading">提交</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { declarationPackageApi, invoiceSummaryApi, taxPeriodApi } from '@/api'
import { generatePackageCode, generateInvoiceCode } from '@/utils'

const router = useRouter()
const currentStep = ref(0)
const loading = ref(false)

const formData = ref({
  code: generatePackageCode(),
  name: '',
  owner: '',
  tax_period: '',
  remark: ''
})

const invoiceData = ref({
  code: generateInvoiceCode(),
  name: '',
  output_summary: 0,
  owner: ''
})

const taxPeriodData = ref({
  code: '',
  name: '',
  input_list: '',
  owner: ''
})

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const nextStep = () => {
  if (currentStep.value < 3) {
    currentStep.value++
  }
}

const submitForm = async () => {
  loading.value = true
  try {
    const packageResponse = await declarationPackageApi.create({
      code: formData.value.code,
      name: formData.value.name,
      owner: formData.value.owner,
      tax_period: formData.value.tax_period,
      remark: formData.value.remark
    })

    const packageId = packageResponse.data.id

    await invoiceSummaryApi.create({
      code: invoiceData.value.code,
      name: invoiceData.value.name,
      output_summary: invoiceData.value.output_summary,
      owner: invoiceData.value.owner,
      package_id: packageId
    })

    await taxPeriodApi.create({
      code: `TP-${Date.now().toString().slice(-6)}`,
      name: taxPeriodData.value.name,
      input_list: taxPeriodData.value.input_list,
      owner: taxPeriodData.value.owner
    })

    ElMessage.success('申报资料包创建成功')
    router.push('/packages')
  } catch (error) {
    ElMessage.error('创建失败，请重试')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.packages-create-page {
  max-width: 800px;
  margin: 0 auto;
}

.step-content {
  min-height: 300px;
}

.confirm-step {
  padding: 20px;
}
</style>