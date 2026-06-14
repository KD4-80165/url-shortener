CREATE TABLE users (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    email       VARCHAR(255) NOT NULL UNIQUE,
    password    VARCHAR(255) NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE urls (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT,
    long_url    TEXT NOT NULL,
    short_code  VARCHAR(20) NOT NULL UNIQUE,
    expires_at  DATETIME,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
    INDEX idx_short_code (short_code)
);

CREATE TABLE clicks (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    url_id      BIGINT NOT NULL,
    clicked_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    ip_address  VARCHAR(50),
    user_agent  TEXT,
    FOREIGN KEY (url_id) REFERENCES urls(id) ON DELETE CASCADE
);