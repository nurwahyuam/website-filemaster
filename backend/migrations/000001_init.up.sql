CREATE TABLE users (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  uuid CHAR(36) CHARACTER SET ascii NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  email VARCHAR(191) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  role ENUM('user','admin') NOT NULL DEFAULT 'user',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  KEY idx_users_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE user_settings (
  user_id BIGINT UNSIGNED PRIMARY KEY,
  language CHAR(5) NOT NULL DEFAULT 'id',
  keep_history BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  CONSTRAINT fk_settings_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE files (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  uuid CHAR(36) CHARACTER SET ascii NOT NULL UNIQUE,
  user_id BIGINT UNSIGNED NULL,
  guest_id CHAR(36) CHARACTER SET ascii NULL,
  original_name VARCHAR(255) NOT NULL,
  storage_key VARCHAR(255) NOT NULL UNIQUE,
  mime_type VARCHAR(127) NOT NULL,
  extension VARCHAR(16) NOT NULL,
  size_bytes BIGINT UNSIGNED NOT NULL,
  sha256 CHAR(64) CHARACTER SET ascii NOT NULL,
  expires_at DATETIME(3) NOT NULL,
  purged_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_files_user (user_id, created_at),
  KEY idx_files_guest (guest_id),
  KEY idx_files_cleanup (purged_at, expires_at),
  CONSTRAINT fk_files_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE processing_jobs (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  uuid CHAR(36) CHARACTER SET ascii NOT NULL UNIQUE,
  user_id BIGINT UNSIGNED NULL,
  guest_id CHAR(36) CHARACTER SET ascii NULL,
  category ENUM('conversion','compression','pdf','archive') NOT NULL,
  operation VARCHAR(50) NOT NULL,
  status ENUM('pending','processing','completed','failed','cancelled') NOT NULL DEFAULT 'pending',
  progress TINYINT UNSIGNED NOT NULL DEFAULT 0,
  error_code VARCHAR(50) NULL,
  error_message VARCHAR(500) NULL,
  started_at DATETIME(3) NULL,
  finished_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  KEY idx_jobs_user (user_id, created_at),
  KEY idx_jobs_guest (guest_id),
  KEY idx_jobs_status (status, created_at),
  CONSTRAINT chk_progress CHECK (progress <= 100),
  CONSTRAINT fk_jobs_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE job_files (
  job_id BIGINT UNSIGNED NOT NULL,
  file_id BIGINT UNSIGNED NOT NULL,
  role ENUM('input','output') NOT NULL,
  position INT UNSIGNED NOT NULL DEFAULT 0,
  PRIMARY KEY (job_id, role, position),
  KEY idx_job_files_file (file_id),
  CONSTRAINT fk_jf_job FOREIGN KEY (job_id) REFERENCES processing_jobs(id) ON DELETE CASCADE,
  CONSTRAINT fk_jf_file FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE conversion_jobs (
  job_id BIGINT UNSIGNED PRIMARY KEY,
  source_format VARCHAR(16) NOT NULL,
  target_format VARCHAR(16) NOT NULL,
  options JSON NULL,
  CONSTRAINT fk_conv_job FOREIGN KEY (job_id) REFERENCES processing_jobs(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE compression_jobs (
  job_id BIGINT UNSIGNED PRIMARY KEY,
  level ENUM('low','medium','high','custom') NOT NULL,
  options JSON NULL,
  original_size BIGINT UNSIGNED NOT NULL,
  result_size BIGINT UNSIGNED NULL,
  CONSTRAINT fk_comp_job FOREIGN KEY (job_id) REFERENCES processing_jobs(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE pdf_jobs (
  job_id BIGINT UNSIGNED PRIMARY KEY,
  page_ranges VARCHAR(500) NULL,
  options JSON NULL,
  total_pages INT UNSIGNED NULL,
  CONSTRAINT fk_pdf_job FOREIGN KEY (job_id) REFERENCES processing_jobs(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE download_logs (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  file_id BIGINT UNSIGNED NOT NULL,
  user_id BIGINT UNSIGNED NULL,
  ip_hash CHAR(64) CHARACTER SET ascii NOT NULL,
  user_agent VARCHAR(255) NULL,
  downloaded_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  KEY idx_dl_file (file_id, downloaded_at),
  KEY idx_dl_user (user_id, downloaded_at),
  CONSTRAINT fk_dl_file FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
  CONSTRAINT fk_dl_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
