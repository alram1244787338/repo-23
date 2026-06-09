-- 税务资料包复核流程流转控制台 数据库初始化脚本

-- 申报资料包表
CREATE TABLE IF NOT EXISTS declaration_packages (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    owner VARCHAR(100) NOT NULL,
    tax_period VARCHAR(20) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT
);

-- 发票汇总表
CREATE TABLE IF NOT EXISTS invoice_summaries (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    owner VARCHAR(100) NOT NULL,
    output_summary DECIMAL(15,2) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT,
    package_id INTEGER REFERENCES declaration_packages(id)
);

-- 纳税期间表
CREATE TABLE IF NOT EXISTS tax_periods (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    owner VARCHAR(100) NOT NULL,
    input_list TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT
);

-- 口径说明表
CREATE TABLE IF NOT EXISTS caliber_descriptions (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    owner VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT
);

-- 差异清单表
CREATE TABLE IF NOT EXISTS discrepancy_lists (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'open',
    owner VARCHAR(100) NOT NULL,
    attachment_package TEXT,
    risk_score DECIMAL(5,2),
    risk_explanation TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT,
    package_id INTEGER REFERENCES declaration_packages(id)
);

-- 附件材料表
CREATE TABLE IF NOT EXISTS attachments (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    owner VARCHAR(100) NOT NULL,
    tax_period VARCHAR(20) NOT NULL,
    file_path VARCHAR(500),
    file_size INTEGER,
    is_missing BOOLEAN DEFAULT FALSE,
    missing_days INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT,
    package_id INTEGER REFERENCES declaration_packages(id)
);

-- 提交记录表
CREATE TABLE IF NOT EXISTS submission_records (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    owner VARCHAR(100) NOT NULL,
    output_summary TEXT,
    submitted_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT,
    package_id INTEGER REFERENCES declaration_packages(id)
);

-- 处理记录表
CREATE TABLE IF NOT EXISTS process_records (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    owner VARCHAR(100) NOT NULL,
    input_list TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT,
    package_id INTEGER REFERENCES declaration_packages(id)
);

-- 异常事件表
CREATE TABLE IF NOT EXISTS exception_events (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'open',
    owner VARCHAR(100) NOT NULL,
    exception_type VARCHAR(50) NOT NULL,
    priority VARCHAR(20) NOT NULL DEFAULT 'medium',
    caliber_description TEXT,
    assigned_to VARCHAR(100),
    closed_at TIMESTAMP WITH TIME ZONE,
    close_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    remark TEXT,
    package_id INTEGER REFERENCES declaration_packages(id),
    attachment_id INTEGER REFERENCES attachments(id)
);

-- 配置表
CREATE TABLE IF NOT EXISTS configs (
    id SERIAL PRIMARY KEY,
    key VARCHAR(100) NOT NULL UNIQUE,
    value TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 时间线事件表
CREATE TABLE IF NOT EXISTS timeline_events (
    id SERIAL PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    entity_id INTEGER NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    event_description TEXT,
    old_status VARCHAR(50),
    new_status VARCHAR(50),
    operator VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX idx_declaration_packages_status ON declaration_packages(status);
CREATE INDEX idx_declaration_packages_tax_period ON declaration_packages(tax_period);
CREATE INDEX idx_invoice_summaries_package ON invoice_summaries(package_id);
CREATE INDEX idx_attachments_package ON attachments(package_id);
CREATE INDEX idx_attachments_missing ON attachments(is_missing, missing_days);
CREATE INDEX idx_discrepancy_lists_package ON discrepancy_lists(package_id);
CREATE INDEX idx_exception_events_status ON exception_events(status);
CREATE INDEX idx_exception_events_priority ON exception_events(priority);
CREATE INDEX idx_timeline_events_entity ON timeline_events(entity_type, entity_id);

-- 插入默认配置
INSERT INTO configs (key, value, description) VALUES
('attachment_missing_threshold_days', '3', '附件缺失阈值天数'),
('completeness_weight_package_status', '0.3', '资料完整率-申报资料包状态权重'),
('completeness_weight_invoice', '0.25', '资料完整率-发票汇总完整性权重'),
('completeness_weight_attachment', '0.25', '资料完整率-附件准时情况权重'),
('completeness_weight_exception', '0.2', '资料完整率-异常次数权重'),
('risk_score_threshold_low', '30', '风险分低阈值'),
('risk_score_threshold_medium', '60', '风险分中阈值'),
('risk_score_threshold_high', '80', '风险分高阈值');