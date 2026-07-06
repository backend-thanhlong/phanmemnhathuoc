import { apiFetch, apiRawFetch } from "@/lib/api/client";

export type ProductType = "drug" | "non_drug";
export type ProductStatus = "active" | "stopped";

export type DrugDetails = {
  active_ingredient: string;
  strength?: string;
  dosage_form?: string;
  route_of_administration?: string;
  registration_number?: string;
  drug_group_id?: string;
  drug_group_name?: string;
  prescription_required: boolean;
  storage_condition?: string;
  special_controlled: boolean;
};

export type ProductSummary = {
  id: string;
  code: string;
  name: string;
  product_type: ProductType;
  status: ProductStatus | string;
  category_id?: string;
  category_name?: string;
  manufacturer_id?: string;
  manufacturer_name?: string;
  base_unit_name?: string;
  active_ingredient?: string;
  strength?: string;
  dosage_form?: string;
  registration_number?: string;
  prescription_required?: boolean;
  default_price?: string;
  created_at?: string;
  updated_at?: string;
};

export type ProductDetail = ProductSummary & {
  package_spec?: string;
  country_of_origin?: string;
  weight?: string;
  note?: string;
  non_drug_type?: string;
  storage_condition?: string;
  created_by?: string;
  updated_by?: string;
  stopped_at?: string;
  stopped_by?: string;
  drug_details?: DrugDetails;
};

export type ProductListParams = {
  search?: string;
  product_type?: ProductType | "";
  status?: ProductStatus | "";
  category_id?: string;
  manufacturer_id?: string;
  is_prescription?: string;
  page?: number;
  page_size?: number;
};

export type ProductListResponse = {
  data: ProductSummary[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
};

export type ProductCategoryOption = {
  id: string;
  code: string;
  name: string;
};

export type ManufacturerOption = {
  id: string;
  code: string;
  name: string;
  country?: string;
};

export type UpsertProductPayload = {
  code: string;
  name: string;
  product_type: ProductType;
  category_id?: string;
  manufacturer_id?: string;
  manufacturer_name?: string;
  package_spec?: string;
  country_of_origin?: string;
  weight?: string;
  note?: string;
  non_drug_type?: string;
  storage_condition?: string;
  base_unit_name?: string;
  drug_details?: {
    active_ingredient: string;
    strength?: string;
    dosage_form?: string;
    route_of_administration?: string;
    registration_number?: string;
    drug_group_id?: string;
    prescription_required: boolean;
    storage_condition?: string;
    special_controlled: boolean;
  };
};

export type ProductBarcode = {
  id: string;
  product_id: string;
  product_unit_id?: string;
  code: string;
  is_default: boolean;
  created_at?: string;
  updated_at?: string;
};

export type ProductBarcodePayload = {
  product_unit_id?: string;
  code: string;
  is_default: boolean;
};

export type ProductUnit = {
  id: string;
  product_id: string;
  code?: string;
  unit_name: string;
  factor_to_base: string;
  is_base: boolean;
  is_purchase_unit: boolean;
  is_sale_unit: boolean;
  created_at?: string;
  updated_at?: string;
};

export type ProductUnitPayload = {
  code?: string;
  unit_name: string;
  factor_to_base: string;
  is_base: boolean;
  is_purchase_unit: boolean;
  is_sale_unit: boolean;
};

export type ProductPrice = {
  id: string;
  product_id: string;
  product_unit_id: string;
  branch_id?: string;
  price_type: string;
  price: string;
  currency: string;
  starts_at: string;
  ends_at?: string;
  created_at?: string;
  updated_at?: string;
};

export type ProductPricePayload = {
  branch_id?: string;
  product_unit_id: string;
  price_type: string;
  price: string;
  currency: string;
  starts_at: string;
  ends_at?: string;
  reason?: string;
};

export type ProductPriceHistory = {
  id: string;
  product_price_id: string;
  product_id: string;
  product_unit_id: string;
  branch_id?: string;
  price_type: string;
  old_price?: string;
  new_price: string;
  changed_by?: string;
  changed_at?: string;
  reason?: string;
};

export type ProductLocation = {
  id: string;
  product_id: string;
  branch_id: string;
  location_name: string;
  note?: string;
  is_default: boolean;
  created_at?: string;
  updated_at?: string;
};

export type ProductLocationPayload = {
  branch_id: string;
  location_name: string;
  note?: string;
  is_default: boolean;
};

export type QuickSearchItem = {
  product_id: string;
  product_code: string;
  product_name: string;
  product_type: ProductType;
  status: string;
  unit_id: string;
  unit_name: string;
  factor_to_base: string;
  matched_barcode?: string;
  sale_price?: string;
  active_ingredient?: string;
  prescription_required: boolean;
};

export type ImportProductsOptions = {
  upsert?: boolean;
  auto_create_refs?: boolean;
};

export type ProductImportError = {
  sheet: string;
  row: number;
  field: string;
  code: string;
  message: string;
};

export type ProductImportResult = {
  import_id: string;
  file_name: string;
  success_count: number;
  failed_count: number;
  created_count: number;
  updated_count: number;
  errors: ProductImportError[];
};

export type ProductImportLog = {
  id: string;
  file_name: string;
  status: string;
  success_count: number;
  failed_count: number;
  created_count: number;
  updated_count: number;
  errors: ProductImportError[];
  started_at?: string;
  finished_at?: string;
  created_at?: string;
};

export type AuditLog = {
  action: string;
  resource_type?: string;
  resource_id?: string;
  user_id?: string;
  created_at?: string;
  before_data?: unknown;
  after_data?: unknown;
  metadata?: unknown;
};

export async function listProducts(params: ProductListParams = {}) {
  return apiFetch<ProductListResponse>(`/products${queryString(params)}`);
}

export async function listProductCategories(params: { search?: string; limit?: number } = {}) {
  return getData<ProductCategoryOption[]>(`/products/categories${queryString(params)}`);
}

export async function createProductCategory(payload: { code?: string; name: string }) {
  const result = await apiFetch<{ category: ProductCategoryOption }>("/products/categories", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return result.category;
}

export async function listManufacturers(params: { search?: string; limit?: number } = {}) {
  return getData<ManufacturerOption[]>(`/products/manufacturers${queryString(params)}`);
}

export async function getProduct(id: string) {
  const payload = await apiFetch<{ product: ProductDetail }>(`/products/${id}`);
  return payload.product;
}

export async function createProduct(payload: UpsertProductPayload) {
  const result = await apiFetch<{ product: ProductDetail }>("/products", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return result.product;
}

export async function updateProduct(id: string, payload: UpsertProductPayload) {
  const result = await apiFetch<{ product: ProductDetail }>(`/products/${id}`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
  return result.product;
}

export async function deleteProduct(id: string) {
  await apiFetch<void>(`/products/${id}`, { method: "DELETE" });
}

export async function stopSellingProduct(id: string) {
  const result = await apiFetch<{ product: ProductDetail }>(`/products/${id}/stop-selling`, {
    method: "POST",
  });
  return result.product;
}

export async function searchProducts(params: { q: string; limit?: number }) {
  const payload = await apiFetch<{ data: QuickSearchItem[] }>(`/products/search${queryString(params)}`);
  return payload.data;
}

export async function getProductByBarcode(code: string) {
  const results = await searchProducts({ q: code, limit: 1 });
  return results[0] ?? null;
}

export async function listProductBarcodes(productId: string) {
  return getData<ProductBarcode[]>(`/products/${productId}/barcodes`);
}

export async function createProductBarcode(productId: string, payload: ProductBarcodePayload) {
  const result = await apiFetch<{ barcode: ProductBarcode }>(`/products/${productId}/barcodes`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return result.barcode;
}

export async function updateProductBarcode(productId: string, barcodeId: string, payload: ProductBarcodePayload) {
  const result = await apiFetch<{ barcode: ProductBarcode }>(`/products/${productId}/barcodes/${barcodeId}`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
  return result.barcode;
}

export async function deleteProductBarcode(productId: string, barcodeId: string) {
  await apiFetch<void>(`/products/${productId}/barcodes/${barcodeId}`, { method: "DELETE" });
}

export async function listProductUnits(productId: string) {
  return getData<ProductUnit[]>(`/products/${productId}/units`);
}

export async function createProductUnit(productId: string, payload: ProductUnitPayload) {
  const result = await apiFetch<{ unit: ProductUnit }>(`/products/${productId}/units`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return result.unit;
}

export async function updateProductUnit(productId: string, unitId: string, payload: ProductUnitPayload) {
  const result = await apiFetch<{ unit: ProductUnit }>(`/products/${productId}/units/${unitId}`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
  return result.unit;
}

export async function deleteProductUnit(productId: string, unitId: string) {
  await apiFetch<void>(`/products/${productId}/units/${unitId}`, { method: "DELETE" });
}

export async function listProductPrices(productId: string) {
  return getData<ProductPrice[]>(`/products/${productId}/prices`);
}

export async function createProductPrice(productId: string, payload: ProductPricePayload) {
  const result = await apiFetch<{ price: ProductPrice }>(`/products/${productId}/prices`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return result.price;
}

export async function updateProductPrice(productId: string, priceId: string, payload: ProductPricePayload) {
  const result = await apiFetch<{ price: ProductPrice }>(`/products/${productId}/prices/${priceId}`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
  return result.price;
}

export async function deleteProductPrice(productId: string, priceId: string) {
  await apiFetch<void>(`/products/${productId}/prices/${priceId}`, { method: "DELETE" });
}

export async function listProductPriceHistory(productId: string) {
  return getData<ProductPriceHistory[]>(`/products/${productId}/price-history`);
}

export async function listProductLocations(productId: string) {
  return getData<ProductLocation[]>(`/products/${productId}/locations`);
}

export async function createProductLocation(productId: string, payload: ProductLocationPayload) {
  const result = await apiFetch<{ location: ProductLocation }>(`/products/${productId}/locations`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return result.location;
}

export async function updateProductLocation(productId: string, locationId: string, payload: ProductLocationPayload) {
  const result = await apiFetch<{ location: ProductLocation }>(`/products/${productId}/locations/${locationId}`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
  return result.location;
}

export async function deleteProductLocation(productId: string, locationId: string) {
  await apiFetch<void>(`/products/${productId}/locations/${locationId}`, { method: "DELETE" });
}

export async function importProducts(file: File, options: ImportProductsOptions = {}) {
  const formData = new FormData();
  formData.append("file", file);
  const response = await apiRawFetch(`/products/import${queryString(options)}`, {
    method: "POST",
    body: formData,
    json: false,
  });
  if (!response.ok) {
    throw new Error(await response.text());
  }
  return (await response.json()) as { success: boolean; data: ProductImportResult };
}

export async function exportProducts(filters: ProductListParams = {}) {
  return downloadExcel(`/products/export${queryString(filters)}`);
}

export async function downloadProductImportTemplate() {
  return downloadExcel("/products/import-template");
}

export async function listProductImportLogs(params: { page?: number; limit?: number } = {}) {
  return getData<ProductImportLog[]>(`/products/import-logs${queryString(params)}`);
}

export async function getProductImportLog(id: string) {
  const payload = await apiFetch<{ import_log: ProductImportLog }>(`/products/import-logs/${id}`);
  return payload.import_log;
}

export async function listProductAuditLogs(productId: string) {
  return getData<AuditLog[]>(`/audit-logs${queryString({ resource_type: "product", resource_id: productId })}`);
}

async function getData<T>(path: string) {
  const payload = await apiFetch<{ data: T }>(path);
  return payload.data;
}

async function downloadExcel(path: string) {
  const response = await apiRawFetch(path, { json: false });
  if (!response.ok) {
    throw new Error(await response.text());
  }
  return {
    blob: await response.blob(),
    fileName: fileNameFromDisposition(response.headers.get("Content-Disposition")),
  };
}

function queryString(params: Record<string, unknown>) {
  const query = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value === undefined || value === null || value === "") {
      return;
    }
    query.set(key, String(value));
  });
  const raw = query.toString();
  return raw ? `?${raw}` : "";
}

function fileNameFromDisposition(value: string | null) {
  if (!value) {
    return undefined;
  }
  const match = /filename="?([^";]+)"?/i.exec(value);
  return match?.[1];
}
