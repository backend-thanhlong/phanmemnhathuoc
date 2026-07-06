UPDATE roles
SET name = CASE code
    WHEN 'SUPER_ADMIN' THEN 'Super Admin he thong'
    WHEN 'MANAGER' THEN 'Quan ly'
    WHEN 'SALES' THEN 'Ban hang'
    WHEN 'OWNER' THEN 'Chu nha thuoc'
    WHEN 'BRANCH_MANAGER' THEN 'Quan ly chi nhanh'
    WHEN 'PHARMACIST_IN_CHARGE' THEN 'Duoc si phu trach chuyen mon'
    WHEN 'CASHIER' THEN 'Nhan vien ban hang'
    WHEN 'WAREHOUSE' THEN 'Thu kho'
    WHEN 'ACCOUNTANT' THEN 'Ke toan'
    ELSE name
  END,
  description = CASE code
    WHEN 'SUPER_ADMIN' THEN 'Super Admin he thong'
    WHEN 'MANAGER' THEN 'Quan ly'
    WHEN 'SALES' THEN 'Ban hang'
    WHEN 'OWNER' THEN 'Chu nha thuoc'
    WHEN 'BRANCH_MANAGER' THEN 'Quan ly chi nhanh'
    WHEN 'PHARMACIST_IN_CHARGE' THEN 'Duoc si phu trach chuyen mon'
    WHEN 'CASHIER' THEN 'Nhan vien ban hang'
    WHEN 'WAREHOUSE' THEN 'Thu kho'
    WHEN 'ACCOUNTANT' THEN 'Ke toan'
    ELSE description
  END
WHERE code IN (
  'SUPER_ADMIN',
  'MANAGER',
  'SALES',
  'OWNER',
  'BRANCH_MANAGER',
  'PHARMACIST_IN_CHARGE',
  'CASHIER',
  'WAREHOUSE',
  'ACCOUNTANT'
);
