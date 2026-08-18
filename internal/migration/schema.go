package migration

const schema = `
CREATE TABLE IF NOT EXISTS clubs (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  total_budget BIGINT NOT NULL DEFAULT 0,
  remaining_budget BIGINT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS members (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  club_id BIGINT NOT NULL,
  name VARCHAR(64) NOT NULL,
  student_no VARCHAR(32) NOT NULL,
  role VARCHAR(16) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_members_club (club_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS reimbursements (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  reimbursement_no VARCHAR(64) NOT NULL,
  club_id BIGINT NOT NULL,
  applicant_id BIGINT NOT NULL,
  activity_name VARCHAR(128) NOT NULL,
  activity_date DATE NOT NULL,
  status VARCHAR(16) NOT NULL,
  total_amount BIGINT NOT NULL DEFAULT 0,
  receipt_url VARCHAR(512) NOT NULL,
  remark VARCHAR(512) NOT NULL DEFAULT '',
  version INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_reimbursement_no (reimbursement_no),
  KEY idx_reimb_club (club_id),
  KEY idx_reimb_applicant (applicant_id),
  KEY idx_reimb_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS expense_items (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  reimbursement_id BIGINT NOT NULL,
  category VARCHAR(64) NOT NULL,
  amount BIGINT NOT NULL,
  description VARCHAR(256) NOT NULL DEFAULT '',
  occurred_date DATE NOT NULL,
  KEY idx_items_reimb (reimbursement_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS approval_records (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  reimbursement_id BIGINT NOT NULL,
  reviewer_id BIGINT NOT NULL,
  action VARCHAR(16) NOT NULL,
  comment VARCHAR(512) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_approval_reimb (reimbursement_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS status_histories (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  reimbursement_id BIGINT NOT NULL,
  from_status VARCHAR(16) NOT NULL,
  to_status VARCHAR(16) NOT NULL,
  operator_id BIGINT NOT NULL,
  reason VARCHAR(512) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_history_reimb (reimbursement_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS expense_categories (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  club_id BIGINT NOT NULL,
  name VARCHAR(64) NOT NULL,
  code VARCHAR(32) NOT NULL,
  limit_amount BIGINT NOT NULL DEFAULT 0,
  active TINYINT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_category_code (club_id, code),
  KEY idx_category_club (club_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS audit_events (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  reimbursement_id BIGINT NOT NULL,
  club_id BIGINT NOT NULL,
  actor_id BIGINT NOT NULL,
  action VARCHAR(32) NOT NULL,
  entity_type VARCHAR(32) NOT NULL,
  entity_id BIGINT NOT NULL,
  detail VARCHAR(1024) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_audit_reimb (reimbursement_id),
  KEY idx_audit_club (club_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS idempotency_keys (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  key_name VARCHAR(128) NOT NULL,
  resource_type VARCHAR(32) NOT NULL,
  resource_id BIGINT NOT NULL DEFAULT 0,
  response_code INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_idempotency_key (key_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS club_budget_logs (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  club_id BIGINT NOT NULL,
  operator_id BIGINT NOT NULL,
  change_type VARCHAR(16) NOT NULL,
  amount BIGINT NOT NULL,
  before_amount BIGINT NOT NULL,
  after_amount BIGINT NOT NULL,
  reason VARCHAR(512) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_budgetlog_club (club_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`

// Seed inserts a baseline club, members and budget so the service is runnable
// out of the box for smoke and tests.
const seed = `
INSERT IGNORE INTO clubs (id, name, total_budget, remaining_budget)
VALUES (1, '科创社团', 1000000, 1000000);

INSERT IGNORE INTO members (id, club_id, name, student_no, role) VALUES
  (1, 1, '张三', 'S1001', 'member'),
  (2, 1, '李老师', 'T1001', 'advisor'),
  (3, 1, '王财务', 'F1001', 'finance');
`
