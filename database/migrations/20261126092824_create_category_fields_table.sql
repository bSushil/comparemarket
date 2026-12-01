-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS category_fields (
    id INT AUTO_INCREMENT PRIMARY KEY,
    field_name VARCHAR(255) NOT NULL,
    field_type ENUM('text', 'number', 'date', 'boolean') NOT NULL,
    field_units VARCHAR(255),
    category_id INT NOT NULL,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS category_fields;