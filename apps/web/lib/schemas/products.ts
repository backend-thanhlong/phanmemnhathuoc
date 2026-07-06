import { z } from "zod";

import { NON_DRUG_TYPES, PRICE_TYPES, PRODUCT_STATUS, PRODUCT_TYPES } from "@/lib/constants/products";

const optionalText = z.string().trim().optional().or(z.literal(""));
const optionalUuid = z
  .string()
  .trim()
  .optional()
  .or(z.literal(""))
  .refine(
    (value) =>
      value === undefined ||
      value === "" ||
      /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value),
    "Giá trị này phải là UUID hợp lệ",
  );
const numericText = z
  .string()
  .trim()
  .optional()
  .or(z.literal(""))
  .refine((value) => value === undefined || value === "" || Number(value) >= 0, "Giá trị phải lớn hơn hoặc bằng 0");

export const drugDetailSchema = z.object({
  active_ingredient: z.string().trim().min(1, "Hoạt chất là bắt buộc"),
  strength: optionalText,
  dosage_form: optionalText,
  route_of_administration: optionalText,
  registration_number: optionalText,
  drug_group_id: optionalUuid,
  prescription_required: z.boolean().default(false),
  storage_condition: optionalText,
  special_controlled: z.boolean().default(false),
});

export const nonDrugSchema = z.object({
  non_drug_type: z.nativeEnum(NON_DRUG_TYPES, { required_error: "Loại hàng hóa khác là bắt buộc" }),
});

export const productBaseSchema = z.object({
  code: z.string().trim().min(1, "Mã hàng là bắt buộc"),
  name: z.string().trim().min(1, "Tên sản phẩm là bắt buộc"),
  product_type: z.nativeEnum(PRODUCT_TYPES),
  category_id: optionalUuid,
  manufacturer_id: optionalUuid,
  manufacturer_name: optionalText,
  package_spec: optionalText,
  country_of_origin: optionalText,
  weight: numericText,
  note: optionalText,
  status: z.nativeEnum(PRODUCT_STATUS).default(PRODUCT_STATUS.ACTIVE),
  non_drug_type: optionalText,
  storage_condition: optionalText,
  base_unit_name: z.string().trim().min(1, "Đơn vị cơ sở là bắt buộc"),
  drug_details: drugDetailSchema.optional(),
  initial_barcode: optionalText,
  initial_price: numericText,
});

export const productCreateSchema = productBaseSchema.superRefine((value, ctx) => {
  if (value.product_type === PRODUCT_TYPES.DRUG && !value.drug_details) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["drug_details"], message: "Thông tin thuốc là bắt buộc" });
  }
  if (value.product_type === PRODUCT_TYPES.NON_DRUG && !value.non_drug_type) {
    ctx.addIssue({
      code: z.ZodIssueCode.custom,
      path: ["non_drug_type"],
      message: "Loại hàng hóa khác là bắt buộc",
    });
  }
});

export const productUpdateSchema = productCreateSchema;

export const productBarcodeSchema = z.object({
  product_unit_id: optionalText,
  code: z.string().trim().min(1, "Mã vạch là bắt buộc"),
  is_default: z.boolean().default(false),
});

export const productUnitSchema = z.object({
  code: optionalText,
  unit_name: z.string().trim().min(1, "Tên đơn vị là bắt buộc"),
  factor_to_base: z
    .string()
    .trim()
    .min(1, "Hệ số quy đổi là bắt buộc")
    .refine((value) => Number(value) > 0, "Hệ số quy đổi phải lớn hơn 0"),
  is_base: z.boolean().default(false),
  is_purchase_unit: z.boolean().default(false),
  is_sale_unit: z.boolean().default(false),
});

export const productPriceSchema = z
  .object({
    branch_id: optionalText,
    product_unit_id: z.string().trim().min(1, "Đơn vị tính là bắt buộc"),
    price_type: z.nativeEnum(PRICE_TYPES),
    price: z
      .string()
      .trim()
      .min(1, "Giá bán là bắt buộc")
      .refine((value) => Number(value) >= 0, "Giá bán phải lớn hơn hoặc bằng 0"),
    currency: z.string().trim().default("VND"),
    starts_at: z.string().trim().min(1, "Ngày hiệu lực là bắt buộc"),
    ends_at: optionalText,
    reason: optionalText,
  })
  .superRefine((value, ctx) => {
    if (value.ends_at && new Date(value.starts_at) >= new Date(value.ends_at)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["ends_at"],
        message: "Ngày hết hiệu lực phải sau ngày hiệu lực",
      });
    }
  });

export const productLocationSchema = z.object({
  branch_id: z.string().trim().min(1, "Chi nhánh là bắt buộc"),
  location_name: z.string().trim().min(1, "Vị trí là bắt buộc"),
  note: optionalText,
  is_default: z.boolean().default(false),
});

export const productImportSchema = z.object({
  file: z.custom<File>((value) => typeof File === "undefined" || value instanceof File, "File Excel là bắt buộc"),
  upsert: z.boolean().default(false),
  auto_create_refs: z.boolean().default(true),
});

export const productFiltersSchema = z.object({
  search: optionalText,
  product_type: optionalText,
  category_id: optionalText,
  manufacturer_id: optionalText,
  status: optionalText,
  is_prescription: optionalText,
  page: z.number().int().positive().default(1),
  page_size: z.number().int().positive().max(100).default(20),
});

export type ProductFormValues = z.infer<typeof productCreateSchema>;
export type ProductBarcodeValues = z.infer<typeof productBarcodeSchema>;
export type ProductUnitValues = z.infer<typeof productUnitSchema>;
export type ProductPriceValues = z.infer<typeof productPriceSchema>;
export type ProductLocationValues = z.infer<typeof productLocationSchema>;
export type ProductImportValues = z.infer<typeof productImportSchema>;
export type ProductFiltersValues = z.infer<typeof productFiltersSchema>;
