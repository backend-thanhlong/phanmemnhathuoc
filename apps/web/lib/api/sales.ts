import { apiFetch } from "@/lib/api/client";

export type POSProduct = {
  product_id: string;
  product_code: string;
  product_name: string;
  unit_id: string;
  unit_name: string;
  factor_to_base: string;
  sale_price: string;
  matched_barcode?: string;
  active_ingredient?: string;
  registration_number?: string;
  prescription_required: boolean;
  available_quantity_base: string;
  next_lot_number?: string;
  next_expiry_date?: string;
};

export type SalePaymentPayload = {
  method: "cash" | "bank_transfer" | "vietqr" | "debt";
  amount: string;
  reference_no?: string;
  note?: string;
};

export type SalePayload = {
  customer_id?: string;
  prescription_id?: string;
  prescription?: {
    customer_id?: string;
    doctor_name?: string;
    clinic_name?: string;
    prescribed_at?: string;
    note?: string;
  };
  order_discount_amount?: string;
  note?: string;
  items: Array<{
    line_key: string;
    product_id: string;
    product_unit_id: string;
    quantity: string;
    unit_price: string;
    discount_amount?: string;
  }>;
  payments: SalePaymentPayload[];
};

export type SaleOrder = {
  id: string;
  branch_id: string;
  customer_id?: string;
  prescription_id?: string;
  order_no: string;
  status: string;
  subtotal: string;
  line_discount_amount: string;
  order_discount_amount: string;
  total_amount: string;
  paid_amount: string;
  debt_amount: string;
  note?: string;
  created_at: string;
  items: SaleOrderItem[];
  payments: SalePayment[];
};

export type SaleOrderItem = {
  id: string;
  line_key: string;
  product_id: string;
  product_code: string;
  product_name: string;
  product_unit_id: string;
  unit_name: string;
  inventory_lot_id: string;
  lot_number: string;
  expiry_date: string;
  quantity: string;
  base_quantity: string;
  unit_price: string;
  discount_amount: string;
  line_total: string;
  returned_quantity_base: string;
};

export type SalePayment = {
  id: string;
  payment_no: string;
  method: string;
  amount: string;
  status: string;
  reference_no?: string;
  paid_at: string;
};

export type Prescription = {
  id: string;
  customer_id?: string;
  customer_name?: string;
  doctor_name?: string;
  clinic_name?: string;
  prescribed_at?: string;
  note?: string;
};

export type Customer = {
  id: string;
  full_name: string;
  phone?: string;
  debt: string;
};

export async function searchPOSProducts(params: { q: string; limit?: number }) {
  const payload = await apiFetch<{ data: POSProduct[] }>(`/pos/products/search${queryString(params)}`);
  return payload.data;
}

export async function createSaleOrder(values: SalePayload) {
  const payload = await apiFetch<{ sale_order: SaleOrder }>("/sales-orders", {
    method: "POST",
    body: JSON.stringify(values),
  });
  return payload.sale_order;
}

export async function getSaleOrder(id: string) {
  const payload = await apiFetch<{ sale_order: SaleOrder }>(`/sales-orders/${id}`);
  return payload.sale_order;
}

export async function cancelSaleOrder(id: string, reason: string) {
  const payload = await apiFetch<{ sale_order: SaleOrder }>(`/sales-orders/${id}/cancel`, {
    method: "POST",
    body: JSON.stringify({ reason }),
  });
  return payload.sale_order;
}

export async function createSaleReturn(
  id: string,
  values: { reason?: string; items: Array<{ sales_item_id: string; quantity: string }> },
) {
  const payload = await apiFetch<{ sale_return: unknown }>(`/sales-orders/${id}/returns`, {
    method: "POST",
    body: JSON.stringify(values),
  });
  return payload.sale_return;
}

export async function listPrescriptions(params: { search?: string; limit?: number } = {}) {
  const payload = await apiFetch<{ data: Prescription[] }>(`/prescriptions${queryString(params)}`);
  return payload.data;
}

export async function listCustomers(params: { search?: string; limit?: number } = {}) {
  const payload = await apiFetch<{ data: Customer[] }>(`/customers${queryString(params)}`);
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
