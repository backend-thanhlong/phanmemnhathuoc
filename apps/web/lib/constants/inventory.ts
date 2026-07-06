import type { BadgeTone } from "@/components/ui/badge";

export const INVENTORY_PERMISSIONS = {
  suppliersView: "suppliers.view",
  suppliersCreate: "suppliers.create",
  suppliersUpdate: "suppliers.update",
  suppliersDelete: "suppliers.delete",
  purchasesView: "purchases.view",
  purchasesCreate: "purchases.create",
  purchasesUpdate: "purchases.update",
  purchasesConfirm: "purchases.confirm",
  purchasesCancel: "purchases.cancel",
  supplierDebtView: "supplier_debt.view",
  supplierDebtPay: "supplier_debt.pay",
  reportsInventory: "reports.inventory",
} as const;

export const INVENTORY_LABELS = {
  suppliersTitle: "Nhà cung cấp",
  suppliersSubtitle: "Quản lý hồ sơ nhà cung cấp, công nợ và lịch sử thanh toán.",
  purchasesTitle: "Nhập hàng",
  purchasesSubtitle: "Lập phiếu nhập, xác nhận tăng tồn kho theo lô và theo dõi công nợ nhà cung cấp.",
  inventoryTitle: "Quản lý Kho",
  inventorySubtitle: "Theo dõi tồn kho theo sản phẩm, chi nhánh, lô, hạn dùng và cảnh báo vận hành.",
  addSupplier: "Thêm nhà cung cấp",
  addPurchase: "Tạo phiếu nhập",
  recordPayment: "Ghi nhận thanh toán",
  confirmPurchase: "Xác nhận nhập kho",
  cancelPurchase: "Hủy phiếu nhập",
  searchSupplier: "Tìm theo tên, mã, mã số thuế, số điện thoại",
  searchPurchase: "Tìm theo số phiếu, số hóa đơn, nhà cung cấp",
  searchInventory: "Tìm theo mã hàng hoặc tên sản phẩm",
  emptySuppliers: "Chưa có nhà cung cấp phù hợp",
  emptyPurchases: "Chưa có phiếu nhập phù hợp",
  emptyInventory: "Chưa có dữ liệu tồn kho phù hợp",
  loading: "Đang tải dữ liệu",
  retry: "Thử lại",
  save: "Lưu",
  close: "Đóng",
  edit: "Sửa",
  delete: "Xóa",
  viewDetail: "Chi tiết",
} as const;

export const SUPPLIER_STATUS_LABELS: Record<string, string> = {
  active: "Đang hợp tác",
  inactive: "Ngừng hợp tác",
};

export const PURCHASE_STATUS_LABELS: Record<string, string> = {
  draft: "Nháp",
  confirmed: "Đã nhập kho",
  canceled: "Đã hủy",
  posted: "Đã ghi sổ",
};

export const PURCHASE_STATUS_BADGE_TONES: Record<string, BadgeTone> = {
  draft: "muted",
  confirmed: "success",
  canceled: "danger",
  posted: "success",
};

export const STOCK_ALERT_LABELS = {
  all: "Tồn kho",
  nearExpiry: "Cận hạn",
  expired: "Hết hạn",
  lowStock: "Tồn thấp",
  supplierDebt: "Công nợ NCC",
  priceComparison: "So sánh giá nhập",
} as const;

export const PAYMENT_METHOD_LABELS: Record<string, string> = {
  cash: "Tiền mặt",
  bank_transfer: "Chuyển khoản",
  card: "Thẻ",
  other: "Khác",
};

export const INVENTORY_ERROR_MESSAGES: Record<string, string> = {
  INVALID_SUPPLIER: "Dữ liệu nhà cung cấp không hợp lệ. Kiểm tra mã, tên và email.",
  SUPPLIER_DUPLICATED: "Mã nhà cung cấp đã tồn tại trong nhà thuốc.",
  SUPPLIER_NOT_FOUND: "Không tìm thấy nhà cung cấp.",
  INVALID_PURCHASE: "Dữ liệu phiếu nhập không hợp lệ. Kiểm tra nhà cung cấp, chi nhánh, sản phẩm, đơn vị, số lượng và giá nhập.",
  PURCHASE_NOT_FOUND: "Không tìm thấy phiếu nhập.",
  INVALID_PURCHASE_STATUS: "Trạng thái phiếu nhập không cho phép thao tác này.",
  INSUFFICIENT_STOCK: "Không đủ tồn kho để hủy phiếu nhập đã xác nhận.",
  BRANCH_ACCESS_DENIED: "Bạn không có quyền thao tác trên chi nhánh này.",
  PERMISSION_DENIED: "Bạn không có quyền thực hiện thao tác này.",
  INTERNAL_ERROR: "Hệ thống chưa xử lý được yêu cầu. Vui lòng kiểm tra log backend.",
};

export const INVENTORY_QUERY_KEYS = {
  suppliers: ["suppliers"] as const,
  supplier: (id: string) => ["suppliers", id] as const,
  supplierDebt: (id: string) => ["suppliers", id, "debt"] as const,
  supplierPayments: (id: string) => ["suppliers", id, "payments"] as const,
  purchaseReceipts: ["purchase-receipts"] as const,
  purchaseReceipt: (id: string) => ["purchase-receipts", id] as const,
  inventory: ["inventory"] as const,
  nearExpiry: ["inventory", "near-expiry"] as const,
  expired: ["inventory", "expired"] as const,
  lowStock: ["inventory", "low-stock"] as const,
  supplierDebtReport: ["reports", "supplier-debts"] as const,
  priceComparison: ["reports", "product-purchase-price-comparison"] as const,
};

export function inventoryErrorMessage(error: unknown) {
  const raw = error instanceof Error ? error.message : String(error);
  try {
    const parsed = JSON.parse(raw) as { error?: string; message?: string };
    if (parsed.error && INVENTORY_ERROR_MESSAGES[parsed.error]) {
      return INVENTORY_ERROR_MESSAGES[parsed.error];
    }
    return parsed.message ?? raw;
  } catch {
    return INVENTORY_ERROR_MESSAGES[raw] ?? raw;
  }
}
