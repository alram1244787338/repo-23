<template>
  <el-config-provider :locale="zhCn">
    <div class="app-container">
      <el-container>
        <el-header class="app-header">
          <div class="header-content">
            <h1>税务资料包复核流程流转控制台</h1>
            <el-menu mode="horizontal" :default-active="activeMenu" router>
              <el-menu-item index="/dashboard">业务驾驶舱</el-menu-item>
              <el-menu-item index="/packages/create">收集申报附件</el-menu-item>
              <el-menu-item index="/caliber/board">核对期间口径</el-menu-item>
              <el-menu-item index="/discrepancy/review">标记差异说明</el-menu-item>
              <el-menu-item index="/exceptions">异常中心</el-menu-item>
              <el-menu-item index="/timeline">追溯时间线</el-menu-item>
              <el-menu-item index="/config">配置页</el-menu-item>
              <el-menu-item index="/reports">报表页</el-menu-item>
            </el-menu>
          </div>
        </el-header>
        <el-main class="app-main">
          <router-view />
        </el-main>
      </el-container>
    </div>
  </el-config-provider>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'

const route = useRoute()
const activeMenu = computed(() => route.path)
</script>

<style>
.app-container {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.app-header {
  background-color: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 0 20px;
}

.header-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 60px;
}

.header-content h1 {
  font-size: 20px;
  color: #303133;
  margin: 0;
}

.app-main {
  padding: 20px;
  min-height: calc(100vh - 60px);
}
</style>