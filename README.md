# 税务资料包复核流程流转控制台

一个前后端分离的业务闭环工具，用于税务申报资料包准备与口径复核运营。

## 项目概述

本项目是一个偏"场景化任务助手"的业务闭环工具，重点是覆盖收集申报附件、标记差异说明、整理提交清单和异常闭环。它不是普通后台管理系统，体现了申报期、销项汇总、进项清单、口径说明、附件包等行业术语。

### 业务场景

税务专员、财务共享专员、资料复核人需要从收集申报附件、核对期间口径、标记差异说明到整理提交清单形成一条端到端业务链路，解决附件缺失、期间错配、口径不一致造成的协同和复核问题。

### 核心功能模块

1. **业务驾驶舱** - 展示资料完整率、差异关闭率、提交提前天数和待处理事项
2. **收集申报附件创建页** - 通过分步表单录入申报资料包、发票汇总、纳税期间
3. **核对期间口径协作看板** - 按阶段、责任人和异常类型拖拽流转
4. **标记差异说明复核页** - 前端调用后端计算API输出风险分和解释
5. **附件缺失与期间错配异常中心** - 支持分派、备注、关闭和复盘
6. **差异清单追溯时间线** - 展示关键事件、附件摘要和状态变化
7. **配置页** - 维护阈值、评分权重、状态机和seed数据
8. **报表页** - 导出CSV/JSON，展示趋势、排名和闭环率

### 核心数据实体

- 申报资料包 (DeclarationPackage)
- 发票汇总 (InvoiceSummary)
- 纳税期间 (TaxPeriod)
- 口径说明 (CaliberDescription)
- 差异清单 (DiscrepancyList)
- 附件材料 (Attachment)
- 提交记录 (SubmissionRecord)
- 处理记录 (ProcessingRecord)
- 异常事件 (ExceptionEvent)

### 领域专属业务规则

1. **附件缺失阈值规则** - 当附件缺失出现且持续超过配置阈值时，系统必须生成高优先级异常，并禁止直接归档
2. **资料完整率计算** - 根据申报资料包状态、发票汇总完整性、收集申报附件准时情况和异常次数加权计算
3. **期间口径核对规则** - 核对期间口径完成前不能进入最终关闭状态，若存在期间错配必须先生成复核任务
4. **资源占用冲突规则** - 同一纳税期间在同一时间窗口内不能重复占用关键资源，冲突时给出替代建议
5. **差异关闭率统计** - 统计页必须能解释差异关闭率变化来源，拆分为正常、异常、超时和人工调整四类

## 技术栈

### 前端
- Vue 3
- TypeScript
- Vite
- Element Plus
- Pinia (状态管理)
- Vue Router
- Axios

### 后端
- Go 1.21+
- Echo Web Framework
- GORM
- PostgreSQL 15

## 安装和运行

### 前置要求

- Node.js 18+
- Go 1.21+

### 1. 启动数据库

### 2. 后端安装和启动

```bash
cd backend

# 安装 Go 依赖
go mod download

# 复制环境配置文件
cp .env.example .env

# 运行数据库迁移
go run main.go migrate

# 导入种子数据
go run main.go seed

# 启动后端服务
go run main.go serve
```

后端服务将在 `http://localhost:8080` 启动。

### 3. 前端安装和启动

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端服务将在 `http://localhost:5173` 启动。

### 4. 使用启动脚本（可选）

```bash
# 初始化数据库
chmod +x scripts/init-db.sh
./scripts/init-db.sh

# 启动前后端服务
chmod +x scripts/start.sh
./scripts/start.sh
```

## API 测试

后端提供以下 REST API 端点：

### 申报资料包 API
- `GET /api/packages` - 获取申报资料包列表
- `GET /api/packages/:id` - 获取单个申报资料包
- `POST /api/packages` - 创建申报资料包
- `PUT /api/packages/:id` - 更新申报资料包
- `DELETE /api/packages/:id` - 删除申报资料包
- `POST /api/packages/:id/status` - 更新状态
- `GET /api/packages/:id/completeness` - 获取资料完整率

### 发票汇总 API
- `GET /api/invoices` - 获取发票汇总列表
- `POST /api/invoices` - 创建发票汇总

### 差异清单 API
- `GET /api/discrepancies` - 获取差异清单列表
- `POST /api/discrepancies/:id/review` - 差异复核（计算风险分）
- `GET /api/discrepancies/close-rate-breakdown` - 获取差异关闭率分解
- `POST /api/discrepancies/batch-recalculate` - 批量重算风险分

### 异常事件 API
- `GET /api/exceptions` - 获取异常事件列表
- `GET /api/exceptions/open` - 获取开放异常
- `POST /api/exceptions/:id/assign` - 分派异常
- `POST /api/exceptions/:id/close` - 关闭异常

### 统计聚合 API
- `GET /api/dashboard/stats` - 获取驾驶舱统计数据
- `GET /api/dashboard/timeline` - 获取时间线事件
- `GET /api/dashboard/trace/:id` - 获取追溯链

### 报表导出 API
- `POST /api/reports/export` - 导出报表

详细的 API 测试示例请参考 `backend/tests/http_examples/api_tests.md`。

## 测试

### 前端测试

```bash
cd frontend
npm run test
```

### 后端测试

```bash
cd backend
go test ./...
```

- [x] 前端能创建业务记录
- [x] 前端调用后端计算API
- [x] 前端展示规则解释
- [x] 前端处理异常
- [x] 前端查看追溯链
- [x] 前端导出报表

## Seed 数据说明

- 正常场景：已完成的申报资料包、已验证的附件材料
- 异常场景：附件缺失、期间错配、口径冲突
- 超时场景：缺失天数超过阈值的附件
- 历史场景：已归档的历史数据
- 计算场景：风险分计算、完整率计算
- 统计场景：差异关闭率分解、驾驶舱统计

## 开发说明

### 前端开发

- 使用 Vue 3 Composition API
- 使用 TypeScript 进行类型检查
- 使用 Pinia 进行状态管理
- 使用 Element Plus 组件库
- 使用 Axios 调用后端 API

### 后端开发

- 使用 Echo 框架处理 HTTP 请求
- 使用 GORM 进行数据库操作
- 采用分层架构：Models -> Repositories -> Services -> API
- 实现了 5 条领域专属业务规则
