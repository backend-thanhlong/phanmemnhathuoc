import type { BadgeTone } from "@/components/ui/badge";

export const ROLE_LABELS: Record<string, string> = {
  SUPER_ADMIN: "Super Admin",
  ADMIN: "Admin",
  MANAGER: "Quản lý",
  SALES: "Bán hàng",
  WAREHOUSE: "Kho",
  OWNER: "Chủ nhà thuốc",
  BRANCH_MANAGER: "Quản lý chi nhánh",
  PHARMACIST_IN_CHARGE: "Dược sĩ phụ trách",
  CASHIER: "Thu ngân",
  ACCOUNTANT: "Kế toán",
};

export const USER_STATUS_LABELS: Record<string, string> = {
  active: "Đang hoạt động",
  inactive: "Tạm khóa",
  suspended: "Tạm khóa",
};

export const PHARMACY_STATUS_LABELS: Record<string, string> = {
  active: "Đang hoạt động",
  inactive: "Tạm khóa",
  suspended: "Tạm khóa",
};

export const PAYMENT_STATUS_LABELS: Record<string, string> = {
  paid: "Đã thanh toán",
  unpaid: "Chưa thanh toán",
  overdue: "Quá hạn",
};

export const STATUS_BADGE_TONES: Record<string, BadgeTone> = {
  active: "success",
  paid: "success",
  inactive: "muted",
  suspended: "warning",
  unpaid: "warning",
  overdue: "danger",
  urgent: "danger",
  open: "default",
  closed: "muted",
};

