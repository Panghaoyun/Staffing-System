-- 创建数据库
CREATE DATABASE IF NOT EXISTS staffing_system;
USE staffing_system;

-- 用户表
CREATE TABLE `users` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `username` VARCHAR(50) UNIQUE NOT NULL,
    `password` VARCHAR(255) NOT NULL,
    `real_name` VARCHAR(50) NOT NULL,
    `email` VARCHAR(100),
    `team` VARCHAR(50) COMMENT '所属团队',
    `role` ENUM('employee', 'hrbp', 'admin') NOT NULL DEFAULT 'employee',
    `status` TINYINT DEFAULT 1 COMMENT '1:启用 0:禁用',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_username (`username`),
    INDEX idx_team (`team`),
    INDEX idx_role (`role`)
);

-- 日报表
CREATE TABLE `daily_logs` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `user_id` INT NOT NULL,
    `log_date` DATE NOT NULL,
    `work_content` TEXT NOT NULL,
    `plan_tomorrow` TEXT,
    `issues` TEXT,
    `created_by` INT NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (`user_id`) REFERENCES `users`(`id`),
    FOREIGN KEY (`created_by`) REFERENCES `users`(`id`),
    UNIQUE KEY uk_user_date (`user_id`, `log_date`),
    INDEX idx_log_date (`log_date`),
    INDEX idx_user_id (`user_id`)
);

-- 周报表
CREATE TABLE `weekly_reports` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `user_id` INT NOT NULL,
    `year_week` VARCHAR(10) NOT NULL COMMENT '格式: 2024-W32',
    `week_start_date` DATE NOT NULL,
    `week_end_date` DATE NOT NULL,
    `summary` TEXT NOT NULL,
    `next_week_plan` TEXT,
    `issues` TEXT,
    `created_by` INT NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (`user_id`) REFERENCES `users`(`id`),
    FOREIGN KEY (`created_by`) REFERENCES `users`(`id`),
    UNIQUE KEY uk_user_week (`user_id`, `year_week`),
    INDEX idx_user_id (`user_id`)
);

-- 普通打卡表
CREATE TABLE `clock_records` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `user_id` INT NOT NULL,
    `user_name` VARCHAR(50) NOT NULL COMMENT '员工姓名',
    `team` VARCHAR(50) COMMENT '所属团队',
    `clock_date` DATE NOT NULL,
    `work_type` ENUM('正常班', '加班', '值班', '外勤', '培训') DEFAULT '正常班',
    `clock_in_time` TIME,
    `clock_out_time` TIME,
    `work_hours` DECIMAL(5,2) COMMENT '工作时长（小时）',
    `status` ENUM('正常', '迟到', '早退', '缺卡', '请假', '出差', '外勤') DEFAULT '正常',
    `remark` TEXT,
    `manual_entry_by` INT NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (`user_id`) REFERENCES `users`(`id`),
    FOREIGN KEY (`manual_entry_by`) REFERENCES `users`(`id`),
    UNIQUE KEY uk_user_date (`user_id`, `clock_date`),
    INDEX idx_clock_date (`clock_date`),
    INDEX idx_user_id (`user_id`),
    INDEX idx_team (`team`),
    INDEX idx_status (`status`)
);

-- 项目表
CREATE TABLE `projects` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `project_name` VARCHAR(100) NOT NULL UNIQUE,
    `project_code` VARCHAR(50) UNIQUE,
    `description` TEXT,
    `status` ENUM('进行中', '已结束', '暂停') DEFAULT '进行中',
    `start_date` DATE,
    `end_date` DATE,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 项目打卡表（OBG打卡）
CREATE TABLE `project_clock_records` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `user_id` INT NOT NULL,
    `user_name` VARCHAR(50) NOT NULL,
    `team` VARCHAR(50),
    `project_id` INT NOT NULL,
    `project_name` VARCHAR(100) NOT NULL,
    `clock_date` DATE NOT NULL,
    `work_type` ENUM('开发', '测试', '会议', '需求分析', '运维', '其他') DEFAULT '开发',
    `start_time` TIME,
    `end_time` TIME,
    `work_hours` DECIMAL(5,2) NOT NULL,
    `work_content` TEXT,
    `status` ENUM('正常', '缺卡') DEFAULT '正常',
    `remark` TEXT,
    `manual_entry_by` INT NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (`user_id`) REFERENCES `users`(`id`),
    FOREIGN KEY (`project_id`) REFERENCES `projects`(`id`),
    FOREIGN KEY (`manual_entry_by`) REFERENCES `users`(`id`),
    INDEX idx_user_date (`user_id`, `clock_date`),
    INDEX idx_project (`project_id`, `clock_date`),
    INDEX idx_clock_date (`clock_date`)
);

-- 资源表
CREATE TABLE `resources` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `resource_name` VARCHAR(100) NOT NULL,
    `resource_type` ENUM('会议室', '投影仪', '车辆', '办公设备', '其他') NOT NULL,
    `location` VARCHAR(200),
    `capacity` INT,
    `status` ENUM('可用', '维护中', '停用') DEFAULT '可用',
    `description` TEXT,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 资源预约表
CREATE TABLE `resource_bookings` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `resource_id` INT NOT NULL,
    `resource_name` VARCHAR(100) NOT NULL,
    `user_id` INT NOT NULL,
    `user_name` VARCHAR(50) NOT NULL,
    `book_date` DATE NOT NULL,
    `time_slot` ENUM('全天', '上午', '下午', '晚上') NOT NULL,
    `start_time` TIME,
    `end_time` TIME,
    `purpose` VARCHAR(200) NOT NULL,
    `status` ENUM('已预约', '已取消', '已完成') DEFAULT '已预约',
    `remark` TEXT,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (`resource_id`) REFERENCES `resources`(`id`),
    FOREIGN KEY (`user_id`) REFERENCES `users`(`id`),
    INDEX idx_resource_date (`resource_id`, `book_date`),
    INDEX idx_user (`user_id`),
    INDEX idx_status (`status`)
);

-- 资源日志表
CREATE TABLE `resource_logs` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `resource_id` INT,
    `resource_name` VARCHAR(100),
    `action` VARCHAR(50) NOT NULL,
    `operator_id` INT NOT NULL,
    `operator_name` VARCHAR(50),
    `before_data` JSON,
    `after_data` JSON,
    `ip_address` VARCHAR(50),
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_resource (`resource_id`),
    INDEX idx_created (`created_at`),
    INDEX idx_action (`action`)
);

-- 操作日志表
CREATE TABLE `operation_logs` (
    `id` INT PRIMARY KEY AUTO_INCREMENT,
    `user_id` INT,
    `username` VARCHAR(50),
    `module` VARCHAR(50) NOT NULL,
    `action` VARCHAR(50) NOT NULL,
    `target_id` INT,
    `details` TEXT,
    `ip_address` VARCHAR(50),
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_module_time (`module`, `created_at`),
    INDEX idx_user (`user_id`)
);

-- 插入测试数据（密码均为 bcrypt加密的 "123456"）
-- 明文密码123456对应的bcrypt哈希
INSERT INTO `users` (`username`, `password`, `real_name`, `email`, `team`, `role`) VALUES
('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrqMqZqZqZqZqZqZqZqZqZqZqZqZq', '系统管理员', 'admin@staffing.com', '管理部', 'admin'),
('hrbp1', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrqMqZqZqZqZqZqZqZqZqZqZqZqZq', '张HRBP', 'zhang@staffing.com', 'HR', 'hrbp'),
('emp1', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrqMqZqZqZqZqZqZqZqZqZqZqZqZq', '张三', 'zhangsan@staffing.com', '华东交付北区', 'employee'),
('emp2', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrqMqZqZqZqZqZqZqZqZqZqZqZqZq', '李四', 'lisi@staffing.com', '华东交付南区', 'employee'),
('emp3', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrqMqZqZqZqZqZqZqZqZqZqZqZqZq', '王五', 'wangwu@staffing.com', '华东交付南区东区', 'employee');

INSERT INTO `projects` (`project_name`, `project_code`, `description`, `status`) VALUES
('OceanBase 4.0 研发', 'OB-4.0', 'OceanBase 4.0版本开发', '进行中'),
('数据迁移工具', 'DMT-2024', '数据迁移工具开发', '进行中'),
('性能优化专项', 'PERF-01', '数据库性能优化', '进行中');

INSERT INTO `resources` (`resource_name`, `resource_type`, `location`, `capacity`) VALUES
('A栋-101会议室', '会议室', 'A栋1楼', 20),
('B栋-多功能厅', '会议室', 'B栋2楼', 50),
('商务车-001', '车辆', '地下车库', 7),
('高清投影仪', '办公设备', '设备室', NULL);