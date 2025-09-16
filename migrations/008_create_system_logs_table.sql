-- 创建系统日志表
CREATE TABLE IF NOT EXISTS system_logs (
    id BIGSERIAL PRIMARY KEY,
    level VARCHAR(20) NOT NULL DEFAULT 'info',
    type VARCHAR(50) NOT NULL,
    message TEXT NOT NULL,
    user_id BIGINT,
    ip VARCHAR(45),
    user_agent TEXT,
    details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- 添加索引以提高查询性能
    INDEX idx_level (level),
    INDEX idx_type (type),
    INDEX idx_user_id (user_id),
    INDEX idx_created_at (created_at),
    INDEX idx_level_type (level, type)
);

-- 添加外键约束（如果需要）
-- ALTER TABLE system_logs ADD CONSTRAINT fk_system_logs_user_id 
-- FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;