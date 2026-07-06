UPDATE roles
SET name = CASE code
    WHEN 'SUPER_ADMIN' THEN 'Super Admin hệ thống'
    WHEN 'MANAGER' THEN 'Quản lý'
    WHEN 'SALES' THEN 'Bán hàng'
    WHEN 'OWNER' THEN 'Chủ nhà thuốc'
    WHEN 'BRANCH_MANAGER' THEN 'Quản lý chi nhánh'
    WHEN 'PHARMACIST_IN_CHARGE' THEN 'Dược sĩ phụ trách chuyên môn'
    WHEN 'CASHIER' THEN 'Nhân viên bán hàng'
    WHEN 'WAREHOUSE' THEN 'Thủ kho'
    WHEN 'ACCOUNTANT' THEN 'Kế toán'
    ELSE name
  END,
  description = CASE code
    WHEN 'SUPER_ADMIN' THEN 'Super Admin hệ thống'
    WHEN 'MANAGER' THEN 'Quản lý'
    WHEN 'SALES' THEN 'Bán hàng'
    WHEN 'OWNER' THEN 'Chủ nhà thuốc'
    WHEN 'BRANCH_MANAGER' THEN 'Quản lý chi nhánh'
    WHEN 'PHARMACIST_IN_CHARGE' THEN 'Dược sĩ phụ trách chuyên môn'
    WHEN 'CASHIER' THEN 'Nhân viên bán hàng'
    WHEN 'WAREHOUSE' THEN 'Thủ kho'
    WHEN 'ACCOUNTANT' THEN 'Kế toán'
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
