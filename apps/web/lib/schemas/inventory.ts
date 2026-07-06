import { z } from "zod";

const optionalText = z.string().trim().optional().or(z.literal(""));
const positiveDecimal = z
  .string()
  .trim()
  .refine((value) => value !== "" && Number(value) > 0, "Giá trị phải lớn hơn 0");
const nonNegativeDecimal = z
  .string()
  .trim()
  .optional()
  .or(z.literal(""))
  .refine((value) => value === undefined || value === "" || Number(value) >= 0, "Giá trị không được âm");

export const supplierSchema = z.object({
  code: z.string().trim().min(1, "Mã nhà cung cấp là bắt buộc"),
  name: z.string().trim().min(1, "Tên nhà cung cấp là bắt buộc"),
  tax_code: optionalText,
  address: optionalText,
  phone: optionalText,
  email: z.string().trim().email("Email không hợp lệ").optional().or(z.literal("")),
  contact_name: optionalText,
  note: optionalText,
  status: z.enum(["active", "inactive"]),
});

export const purchaseReceiptItemSchema = z.object({
  product_id: z.string().uuid("Sản phẩm không hợp lệ"),
  product_unit_id: z.string().uuid("Đơn vị nhập không hợp lệ"),
  quantity: positiveDecimal,
  unit_price: nonNegativeDecimal.default("0"),
  lot_number: optionalText,
  expiry_date: optionalText,
  tax_rate: nonNegativeDecimal.default("0"),
  discount_amount: nonNegativeDecimal.default("0"),
  note: optionalText,
});

export const purchaseReceiptSchema = z.object({
  branch_id: z.string().uuid("Chi nhánh nhập không hợp lệ"),
  supplier_id: z.string().uuid("Nhà cung cấp không hợp lệ"),
  purchase_order_id: optionalText,
  receipt_no: z.string().trim().min(1, "Số phiếu nhập là bắt buộc"),
  document_no: optionalText,
  invoice_no: optionalText,
  received_at: z.string().trim().min(1, "Ngày nhập là bắt buộc"),
  note: optionalText,
  items: z.array(purchaseReceiptItemSchema).min(1, "Phiếu nhập phải có ít nhất một dòng hàng"),
});

export const supplierPaymentSchema = z.object({
  branch_id: optionalText,
  purchase_receipt_id: optionalText,
  payment_no: z.string().trim().min(1, "Số phiếu thanh toán là bắt buộc"),
  amount: positiveDecimal,
  payment_method: z.enum(["cash", "bank_transfer", "card", "other"]),
  paid_at: z.string().trim().min(1, "Ngày thanh toán là bắt buộc"),
  note: optionalText,
});
