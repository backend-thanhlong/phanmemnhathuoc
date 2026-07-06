import type { BadgeTone } from "@/components/ui/badge";

export const PRODUCT_PERMISSIONS = {
  view: "products.view",
  create: "products.create",
  update: "products.update",
  delete: "products.delete",
  stopSelling: "products.stop_selling",
  import: "products.import",
  export: "products.export",
  managePrice: "products.manage_price",
  manageBarcode: "products.manage_barcode",
  manageUnit: "products.manage_unit",
  manageLocation: "products.manage_location",
  auditRead: "audit.read",
} as const;

export const PRODUCT_TYPES = {
  DRUG: "drug",
  NON_DRUG: "non_drug",
} as const;

export type ProductType = (typeof PRODUCT_TYPES)[keyof typeof PRODUCT_TYPES];

export const PRODUCT_TYPE_LABELS: Record<ProductType, string> = {
  [PRODUCT_TYPES.DRUG]: "Thuốc",
  [PRODUCT_TYPES.NON_DRUG]: "Hàng hóa khác",
};

export const PRODUCT_STATUS = {
  ACTIVE: "active",
  STOPPED: "stopped",
} as const;

export type ProductStatus = (typeof PRODUCT_STATUS)[keyof typeof PRODUCT_STATUS];

export const PRODUCT_STATUS_LABELS: Record<ProductStatus, string> = {
  [PRODUCT_STATUS.ACTIVE]: "Đang kinh doanh",
  [PRODUCT_STATUS.STOPPED]: "Ngừng kinh doanh",
};

export const PRODUCT_STATUS_BADGE_TONES: Record<string, BadgeTone> = {
  active: "success",
  stopped: "warning",
  deleted: "danger",
};

export const NON_DRUG_TYPES = {
  COSMETIC: "cosmetic",
  HEALTH_SUPPLEMENT: "health_supplement",
  MEDICAL_DEVICE: "medical_device",
  MEDICAL_SUPPLY: "medical_supply",
  CONSUMER_GOOD: "consumer_good",
} as const;

export type NonDrugType = (typeof NON_DRUG_TYPES)[keyof typeof NON_DRUG_TYPES];

export const NON_DRUG_TYPE_LABELS: Record<NonDrugType, string> = {
  [NON_DRUG_TYPES.COSMETIC]: "Mỹ phẩm",
  [NON_DRUG_TYPES.HEALTH_SUPPLEMENT]: "Thực phẩm bảo vệ sức khỏe",
  [NON_DRUG_TYPES.MEDICAL_DEVICE]: "Thiết bị y tế",
  [NON_DRUG_TYPES.MEDICAL_SUPPLY]: "Vật tư y tế",
  [NON_DRUG_TYPES.CONSUMER_GOOD]: "Hàng tiêu dùng",
};

export const PRICE_TYPES = {
  RETAIL: "retail",
  WHOLESALE: "wholesale",
  PROMOTION: "promotion",
} as const;

export type PriceType = (typeof PRICE_TYPES)[keyof typeof PRICE_TYPES];

export const PRICE_TYPE_LABELS: Record<PriceType, string> = {
  [PRICE_TYPES.RETAIL]: "Bán lẻ",
  [PRICE_TYPES.WHOLESALE]: "Bán sỉ",
  [PRICE_TYPES.PROMOTION]: "Khuyến mãi",
};

export const PRODUCT_PAGE_LABELS = {
  title: "Thuốc & Hàng hóa",
  listSubtitle: "Quản lý danh mục thuốc, hàng hóa, đơn vị tính, mã vạch, giá bán và vị trí lưu trữ.",
  searchPlaceholder: "Tìm theo mã hàng, mã vạch, tên, hoạt chất, số đăng ký, nhà sản xuất",
  addProduct: "Thêm sản phẩm",
  importExcel: "Import Excel",
  exportExcel: "Export Excel",
  importTemplate: "Tải file mẫu import",
  viewDetail: "Xem chi tiết",
  edit: "Sửa",
  stopSelling: "Ngừng kinh doanh",
  delete: "Xóa mềm",
  retry: "Thử lại",
  cancel: "Hủy",
  save: "Lưu",
  create: "Tạo mới",
  update: "Cập nhật",
  actions: "Thao tác",
  loading: "Đang tải dữ liệu",
  empty: "Chưa có sản phẩm phù hợp",
  error: "Không tải được dữ liệu",
  noPermission: "Bạn không có quyền thực hiện thao tác này.",
  importPartial: "Một số dòng đã được import, một số dòng bị lỗi.",
  deletedUnavailable: "Không thể xóa sản phẩm đã phát sinh giao dịch. Hãy ngừng kinh doanh sản phẩm.",
} as const;

export const PRODUCT_TABLE_COLUMNS = {
  code: "Mã hàng",
  name: "Tên sản phẩm",
  productType: "Loại",
  category: "Nhóm hàng",
  activeIngredient: "Hoạt chất",
  registrationNumber: "Số đăng ký",
  manufacturer: "Nhà sản xuất",
  defaultPrice: "Giá bán mặc định",
  status: "Trạng thái",
  actions: "Thao tác",
} as const;

export const PRODUCT_FORM_LABELS = {
  general: "Thông tin chung",
  drug: "Thông tin thuốc",
  nonDrug: "Thông tin hàng hóa khác",
  initialUnit: "Đơn vị tính ban đầu",
  initialBarcode: "Mã vạch ban đầu",
  initialPrice: "Giá bán mặc định",
  code: "Mã hàng",
  name: "Tên sản phẩm",
  productType: "Loại sản phẩm",
  categoryId: "Nhóm hàng",
  packageSpec: "Quy cách đóng gói",
  manufacturerId: "Nhà sản xuất",
  countryOfOrigin: "Nước sản xuất",
  weight: "Trọng lượng",
  note: "Ghi chú",
  status: "Trạng thái",
  nonDrugType: "Loại hàng hóa khác",
  storageCondition: "Điều kiện bảo quản",
  activeIngredient: "Hoạt chất",
  strength: "Hàm lượng",
  dosageForm: "Dạng bào chế",
  routeOfAdministration: "Đường dùng",
  registrationNumber: "Số đăng ký",
  drugGroupId: "Nhóm thuốc",
  prescriptionRequired: "Thuốc kê đơn",
  specialControlled: "Thuốc kiểm soát đặc biệt",
  baseUnitName: "Đơn vị cơ sở",
  barcode: "Mã vạch",
  salePrice: "Giá bán",
} as const;

export const PRODUCT_TAB_LABELS = {
  general: "Thông tin chung",
  drug: "Thông tin thuốc",
  units: "Đơn vị & Quy đổi",
  barcodes: "Mã vạch",
  prices: "Giá bán",
  locations: "Vị trí",
  audit: "Lịch sử thay đổi",
} as const;

export const PRODUCT_ERROR_MESSAGES: Record<string, string> = {
  PRODUCT_NOT_FOUND: "Không tìm thấy sản phẩm.",
  PRODUCT_CODE_DUPLICATED: "Mã hàng đã tồn tại.",
  DUPLICATE_PRODUCT_CODE: "Mã hàng đã tồn tại.",
  BARCODE_DUPLICATED: "Mã vạch đã tồn tại.",
  UNIT_DUPLICATED: "Đơn vị tính đã tồn tại.",
  BASE_UNIT_REQUIRED: "Sản phẩm phải có một đơn vị cơ sở.",
  MULTIPLE_BASE_UNITS: "Mỗi sản phẩm chỉ được có một đơn vị cơ sở.",
  CANNOT_DELETE_BASE_UNIT: "Không thể xóa đơn vị cơ sở.",
  CANNOT_DELETE_UNIT_WITH_TRANSACTIONS: "Không thể xóa đơn vị đã phát sinh giao dịch.",
  PRICE_DUPLICATED: "Đã tồn tại giá bán đang hiệu lực cho đơn vị/chi nhánh này.",
  PRICE_EFFECTIVE_DATE_INVALID: "Ngày hiệu lực giá bán không hợp lệ.",
  BRANCH_ACCESS_DENIED: "Bạn không có quyền thao tác trên chi nhánh này.",
  PERMISSION_DENIED: "Bạn không có quyền thực hiện thao tác này.",
  INVALID_EXCEL_FILE: "File Excel không hợp lệ.",
  MISSING_REQUIRED_SHEET: "File Excel thiếu sheet bắt buộc.",
  MISSING_REQUIRED_COLUMN: "File Excel thiếu cột bắt buộc.",
  IMPORT_PARTIAL_SUCCESS: "Import thành công một phần.",
  IMPORT_FAILED: "Import thất bại.",
  PRODUCT_HAS_TRANSACTIONS: "Sản phẩm đã phát sinh giao dịch, chỉ có thể ngừng kinh doanh.",
  PRODUCT_STOPPED: "Sản phẩm đã ngừng kinh doanh.",
  INVALID_REQUEST: "Dữ liệu gửi lên không hợp lệ.",
  INVALID_PRODUCT: "Dữ liệu sản phẩm không hợp lệ. Kiểm tra các trường bắt buộc và các trường ID.",
};

export const PRODUCT_QUERY_KEYS = {
  products: ["products"] as const,
  product: (id: string) => ["products", id] as const,
  units: (id: string) => ["products", id, "units"] as const,
  barcodes: (id: string) => ["products", id, "barcodes"] as const,
  prices: (id: string) => ["products", id, "prices"] as const,
  priceHistory: (id: string) => ["products", id, "price-history"] as const,
  locations: (id: string) => ["products", id, "locations"] as const,
  audit: (id: string) => ["products", id, "audit"] as const,
};

export function productErrorMessage(error: unknown) {
  const raw = error instanceof Error ? error.message : String(error);
  try {
    const parsed = JSON.parse(raw) as { error?: string; message?: string };
    if (parsed.error && PRODUCT_ERROR_MESSAGES[parsed.error]) {
      return PRODUCT_ERROR_MESSAGES[parsed.error];
    }
    return parsed.message ?? raw;
  } catch {
    return PRODUCT_ERROR_MESSAGES[raw] ?? raw;
  }
}
