
CREATE DATABASE inventory_db;

USE inventory_db;

CREATE TABLE products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(100) NOT NULL,
    stock INT NOT NULL,
    price DECIMAL(12,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO products (name, category, stock, price)
VALUES
('Laptop Asus', 'Elektronik', 10, 7500000),
('Mouse Logitech', 'Aksesoris', 25, 150000),
('Keyboard Rexus', 'Aksesoris', 15, 250000);
