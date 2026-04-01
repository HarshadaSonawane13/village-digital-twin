CREATE TABLE scheme_applications (
  id INT AUTO_INCREMENT PRIMARY KEY,
  house_id INT NOT NULL,
  scheme_id VARCHAR(50) NOT NULL,
  status ENUM('applied', 'approved', 'rejected', 'benefited') NOT NULL,
  applied_date DATE,
  approved_date DATE,
  benefit_date DATE,
  remarks TEXT,
  FOREIGN KEY (house_id) REFERENCES houses(house_id)
);

INSERT INTO scheme_applications (house_id, scheme_id, status) VALUES
(2, 'toilet', 'applied'),
(5, 'toilet', 'approved'),
(8, 'toilet', 'rejected'),
(12, 'toilet', 'benefited'),
(3, 'pmay', 'applied'),
(7, 'pmay', 'benefited'),
(10, 'water', 'approved'),
(14, 'electricity', 'applied');
