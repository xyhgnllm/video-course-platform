-- 创建聊天消息表
CREATE TABLE IF NOT EXISTS chat_messages (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL CHECK (role IN ('user', 'assistant', 'system')),
    content TEXT NOT NULL,
    metadata JSONB,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建聊天会话表
CREATE TABLE IF NOT EXISTS chat_sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id VARCHAR(255) UNIQUE NOT NULL,
    title VARCHAR(255),
    context JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    last_message TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建AI使用日志表
CREATE TABLE IF NOT EXISTS ai_usage_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id VARCHAR(255),
    feature_type VARCHAR(100) NOT NULL,
    model VARCHAR(100),
    prompt_tokens INTEGER DEFAULT 0,
    output_tokens INTEGER DEFAULT 0,
    total_tokens INTEGER DEFAULT 0,
    cost DECIMAL(10,6) DEFAULT 0,
    response_time INTEGER DEFAULT 0,
    success BOOLEAN DEFAULT TRUE,
    error_message TEXT,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建AI反馈表
CREATE TABLE IF NOT EXISTS ai_feedback (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    message_id INTEGER NOT NULL REFERENCES chat_messages(id) ON DELETE CASCADE,
    rating INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    feedback TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建AI提示模板表
CREATE TABLE IF NOT EXISTS ai_prompt_templates (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    template TEXT NOT NULL,
    variables JSONB,
    is_active BOOLEAN DEFAULT TRUE,
    version INTEGER DEFAULT 1,
    created_by INTEGER REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建AI模型配置表
CREATE TABLE IF NOT EXISTS ai_model_configs (
    id SERIAL PRIMARY KEY,
    model_name VARCHAR(255) UNIQUE NOT NULL,
    provider VARCHAR(100) NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    description TEXT,
    max_tokens INTEGER DEFAULT 4000,
    cost_per_1k DECIMAL(10,6) DEFAULT 0,
    is_available BOOLEAN DEFAULT TRUE,
    is_default BOOLEAN DEFAULT FALSE,
    capabilities JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建用户AI偏好表
CREATE TABLE IF NOT EXISTS user_ai_preferences (
    id SERIAL PRIMARY KEY,
    user_id INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    preferred_model VARCHAR(255),
    chat_style VARCHAR(50) DEFAULT 'friendly',
    language VARCHAR(10) DEFAULT 'zh-CN',
    auto_suggestions BOOLEAN DEFAULT TRUE,
    context_aware BOOLEAN DEFAULT TRUE,
    data_collection BOOLEAN DEFAULT TRUE,
    notifications BOOLEAN DEFAULT TRUE,
    max_history_days INTEGER DEFAULT 30,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_chat_messages_user_session ON chat_messages(user_id, session_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_timestamp ON chat_messages(timestamp);
CREATE INDEX IF NOT EXISTS idx_chat_sessions_user_id ON chat_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_chat_sessions_session_id ON chat_sessions(session_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_logs_user_id ON ai_usage_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_logs_timestamp ON ai_usage_logs(timestamp);
CREATE INDEX IF NOT EXISTS idx_ai_usage_logs_feature_type ON ai_usage_logs(feature_type);
CREATE INDEX IF NOT EXISTS idx_ai_feedback_user_id ON ai_feedback(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_feedback_message_id ON ai_feedback(message_id);

-- 插入默认AI模型配置
INSERT INTO ai_model_configs (model_name, provider, display_name, description, max_tokens, cost_per_1k, is_available, is_default, capabilities) VALUES
('anthropic/claude-3-haiku', 'openrouter', 'Claude 3 Haiku', '快速响应的AI模型，适合日常对话', 4000, 0.0005, TRUE, TRUE, '{"chat": true, "analysis": true, "translation": true}'),
('anthropic/claude-3-sonnet', 'openrouter', 'Claude 3 Sonnet', '平衡性能和质量的AI模型', 4000, 0.003, TRUE, FALSE, '{"chat": true, "analysis": true, "translation": true, "coding": true}'),
('openai/gpt-3.5-turbo', 'openrouter', 'GPT-3.5 Turbo', 'OpenAI的高效对话模型', 4000, 0.002, TRUE, FALSE, '{"chat": true, "analysis": true, "translation": true}'),
('openai/gpt-4', 'openrouter', 'GPT-4', 'OpenAI的最强大模型', 8000, 0.03, TRUE, FALSE, '{"chat": true, "analysis": true, "translation": true, "coding": true, "reasoning": true}');

-- 插入默认提示模板
INSERT INTO ai_prompt_templates (name, description, category, template, variables, is_active, version) VALUES
('course_summary', '课程摘要生成模板', 'course', '请为以下课程生成详细摘要：\n课程标题：{{course_title}}\n课程描述：{{course_description}}\n课时列表：{{lessons}}\n\n请提供：1. 课程概述 2. 主要知识点 3. 难度评估 4. 预估学习时间 5. 前置知识要求', '{"course_title": "string", "course_description": "string", "lessons": "array"}', TRUE, 1),
('quiz_generation', '测试题目生成模板', 'quiz', '基于以下课时内容生成{{question_count}}道选择题：\n课时标题：{{lesson_title}}\n课时描述：{{lesson_description}}\n\n要求：1. 每道题4个选项 2. 测试核心概念理解 3. 包含详细解释 4. 难度适中', '{"lesson_title": "string", "lesson_description": "string", "question_count": "number"}', TRUE, 1),
('concept_explanation', '概念解释模板', 'explanation', '请详细解释以下概念：\n概念：{{concept}}\n上下文：{{context}}\n\n请提供：1. 清晰易懂的解释 2. 实际例子 3. 相关概念 4. 难度评估', '{"concept": "string", "context": "string"}', TRUE, 1),
('learning_plan', '学习计划生成模板', 'planning', '基于用户信息制定个性化学习计划：\n学习风格：{{learning_style}}\n难度水平：{{difficulty_level}}\n感兴趣主题：{{topics}}\n每日可用时间：{{time_available}}分钟\n学习目标：{{goals}}\n\n请提供：1. 详细学习计划 2. 学习里程碑 3. 推荐课程 4. 预估完成时间', '{"learning_style": "string", "difficulty_level": "string", "topics": "array", "time_available": "number", "goals": "array"}', TRUE, 1);

-- 更新时间戳触发器
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_chat_sessions_updated_at BEFORE UPDATE ON chat_sessions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_chat_messages_updated_at BEFORE UPDATE ON chat_messages FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_ai_prompt_templates_updated_at BEFORE UPDATE ON ai_prompt_templates FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_ai_model_configs_updated_at BEFORE UPDATE ON ai_model_configs FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_user_ai_preferences_updated_at BEFORE UPDATE ON user_ai_preferences FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();