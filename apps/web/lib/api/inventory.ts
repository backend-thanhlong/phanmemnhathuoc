import { apiFetch } from "@/lib/api/client";

export type Supplier = {
  id: string;
  code: string;
  name: string;
  tax_code?: string;
  address?: string;
  phone?: string;
  email?: string;
  contact_name?: string;
  note?: string;
  status: string;
  total_purchased?: string;
  total_paid?: string;
  debt_amount?: string;
  created_at?: string;
  updated_at?: string;
};

export type SupplierPayload = {
  code: string;
  name: string;
  tax_code?: string;
  address?: string;
  phone?: string;
  email?: string;
  contact_name?: string;
  note?: string;
  status: string;
};

export type SupplierListResponse = {
  data: Supplier[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
};

export type PurchaseReceiptItemPayload = {
  product_id: string;
  product_unit_id: string;
  quantity: string;
  unit_price: string;
  lot_number?: string;
  expiry_date?: string;
  tax_rate?: string;
  discount_amount?: string;
  note?: string;
};

export type PurchaseReceiptPayload = {
  branch_id: string;
  supplier_id: string;
  purchase_order_id?: string;
  receipt_no: string;
  document_no?: string;
  invoice_no?: string;
  received_at: string;
  note?: string;
  items: PurchaseReceiptItemPayload[];
};

export type PurchaseReceiptItem = PurchaseReceiptItemPayload & {
  id: string;
  product_code?: string;
  product_name?: string;
  unit_name?: string;
  base_quantity: string;
  tax_amount: string;
  line_total: string;
};

export type PurchaseReceipt = {
  id: string;
  branch_id: string;
  branch_name?: string;
  supplier_id: string;
  supplier_name?: string;
  receipt_no: string;
  document_no?: string;
  invoice_no?: string;
  received_at: string;
  status: string;
  note?: string;
  subtotal: string;
  tax_amount: string;
  discount_amount: string;
  total_amount: string;
  paid_amount: string;
  payable_amount: string;
  items?: PurchaseReceiptItem[];
  created_at?: string;
  confirmed_at?: string;
  canceled_at?: string;
};

export type PurchaseReceiptListResponse = {
  data: PurchaseReceipt[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
};

export type SupplierPaymentPayload = {
  branch_id?: string;
  purchase_receipt_id?: string;
  payment_no: string;
  amount: string;
  payment_method: string;
  paid_at: string;
  note?: string;
};

export type SupplierPayment = SupplierPaymentPayload & {
  id: string;
  supplier_id: string;
  receipt_no?: string;
  created_at?: string;
};

export type SupplierDebt = {
  supplier_id: string;
  supplier_code: string;
  supplier_name: string;
  total_purchased: string;
  total_paid: string;
  debt_amount: string;
};

export type InventoryStock = {
  branch_id: string;
  branch_name: string;
  product_id: string;
  product_code: string;
  product_name: string;
  base_unit_name: string;
  inventory_lot_id?: string;
  lot_number?: string;
  expiry_date?: string;
  quantity_base: string;
  purchase_price?: string;
  updated_at?: string;
};

export type PriceComparison = {
  product_id: string;
  product_code: string;
  product_name: string;
  supplier_id: string;
  supplier_name: string;
  unit_name: string;
  min_price: string;
  max_price: string;
  avg_price: string;
  last_received_at?: string;
};

export async function listSuppliers(params: { search?: string; page?: number; page_size?: number } = {}) {
  return apiFetch<SupplierListResponse>(`/suppliers${queryString(params)}`);
}

export async function getSupplier(id: string) {
  const payload = await apiFetch<{ supplier: Supplier }>(`/suppliers/${id}`);
  return payload.supplier;
}

export async function createSupplier(values: SupplierPayload) {
  const payload = await apiFetch<{ supplier: Supplier }>("/suppliers", {
    method: "POST",
    body: JSON.stringify(values),
  });
  return payload.supplier;
}

export async function updateSupplier(id: string, values: SupplierPayload) {
  const payload = await apiFetch<{ supplier: Supplier }>(`/suppliers/${id}`, {
    method: "PATCH",
    body: JSON.stringify(values),
  });
  return payload.supplier;
}

export async function deleteSupplier(id: string) {
  await apiFetch<void>(`/suppliers/${id}`, { method: "DELETE" });
}

export async function getSupplierDebt(id: string) {
  const payload = await apiFetch<{ debt: SupplierDebt }>(`/suppliers/${id}/debt`);
  return payload.debt;
}

export async function listSupplierPayments(id: string, params: { page?: number; page_size?: number } = {}) {
  return getData<SupplierPayment[]>(`/suppliers/${id}/payments${queryString(params)}`);
}

export async function createSupplierPayment(id: string, values: SupplierPaymentPayload) {
  const payload = await apiFetch<{ payment: SupplierPayment }>(`/suppliers/${id}/payments`, {
    method: "POST",
    body: JSON.stringify(values),
  });
  return payload.payment;
}

export async function listPurchaseReceipts(
  params: { search?: string; status?: string; branch_id?: string; page?: number; page_size?: number } = {},
) {
  return apiFetch<PurchaseReceiptListResponse>(`/purchase-receipts${queryString(params)}`);
}

export async function getPurchaseReceipt(id: string) {
  const payload = await apiFetch<{ purchase_receipt: PurchaseReceipt }>(`/purchase-receipts/${id}`);
  return payload.purchase_receipt;
}

export async function createPurchaseReceipt(values: PurchaseReceiptPayload) {
  const payload = await apiFetch<{ purchase_receipt: PurchaseReceipt }>("/purchase-receipts", {
    method: "POST",
    body: JSON.stringify(values),
  });
  return payload.purchase_receipt;
}

export async function updatePurchaseReceipt(id: string, values: PurchaseReceiptPayload) {
  const payload = await apiFetch<{ purchase_receipt: PurchaseReceipt }>(`/purchase-receipts/${id}`, {
    method: "PATCH",
    body: JSON.stringify(values),
  });
  return payload.purchase_receipt;
}

export async function confirmPurchaseReceipt(id: string) {
  const payload = await apiFetch<{ purchase_receipt: PurchaseReceipt }>(`/purchase-receipts/${id}/confirm`, {
    method: "POST",
  });
  return payload.purchase_receipt;
}

export async function cancelPurchaseReceipt(id: string, reason: string) {
  const payload = await apiFetch<{ purchase_receipt: PurchaseReceipt }>(`/purchase-receipts/${id}/cancel`, {
    method: "POST",
    body: JSON.stringify({ reason }),
  });
  return payload.purchase_receipt;
}

export async function listInventoryStock(
  params: { branch_id?: string; product_id?: string; search?: string; page?: number; page_size?: number } = {},
) {
  return getData<InventoryStock[]>(`/inventory/balances${queryString(params)}`);
}

export async function listNearExpiry(params: { branch_id?: string; days?: number } = {}) {
  return getData<InventoryStock[]>(`/inventory/near-expiry${queryString(params)}`);
}

export async function listExpired(params: { branch_id?: string } = {}) {
  return getData<InventoryStock[]>(`/inventory/expired${queryString(params)}`);
}

export async function listLowStock(params: { branch_id?: string; threshold?: string } = {}) {
  return getData<InventoryStock[]>(`/inventory/low-stock${queryString(params)}`);
}

export async function listSupplierDebtReport(params: { include_zero?: boolean } = {}) {
  return getData<SupplierDebt[]>(`/reports/supplier-debts${queryString(params)}`);
}

export async function listPurchasePriceComparison(params: { product_id?: string } = {}) {
  return getData<PriceComparison[]>(`/reports/product-purchase-price-comparison${queryString(params)}`);
}

async function getData<T>(path: string) {
  const payload = await apiFetch<{ data: T }>(path);
  return payload.data;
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
