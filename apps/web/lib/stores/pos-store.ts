"use client";

import { create } from "zustand";

import type { POSProduct } from "@/lib/api/sales";

export type POSCartLine = {
  lineKey: string;
  productId: string;
  productCode: string;
  productName: string;
  unitId: string;
  unitName: string;
  factorToBase: string;
  quantity: string;
  unitPrice: string;
  discountAmount: string;
  prescriptionRequired: boolean;
  availableQuantityBase: string;
  nextLotNumber?: string;
  nextExpiryDate?: string;
};

type POSState = {
  lines: POSCartLine[];
  orderDiscountAmount: string;
  note: string;
  addProduct: (product: POSProduct) => void;
  updateLine: (lineKey: string, patch: Partial<Pick<POSCartLine, "quantity" | "unitPrice" | "discountAmount">>) => void;
  removeLine: (lineKey: string) => void;
  clear: () => void;
  setOrderDiscountAmount: (value: string) => void;
  setNote: (value: string) => void;
};

export const usePOSStore = create<POSState>((set) => ({
  lines: [],
  orderDiscountAmount: "0",
  note: "",
  addProduct: (product) =>
    set((state) => {
      const existing = state.lines.find((line) => line.productId === product.product_id && line.unitId === product.unit_id);
      if (existing) {
        return {
          lines: state.lines.map((line) =>
            line.lineKey === existing.lineKey ? { ...line, quantity: formatNumber(Number(line.quantity || 0) + 1) } : line,
          ),
        };
      }
      return {
        lines: [
          ...state.lines,
          {
            lineKey: crypto.randomUUID(),
            productId: product.product_id,
            productCode: product.product_code,
            productName: product.product_name,
            unitId: product.unit_id,
            unitName: product.unit_name,
            factorToBase: product.factor_to_base,
            quantity: "1",
            unitPrice: product.sale_price,
            discountAmount: "0",
            prescriptionRequired: product.prescription_required,
            availableQuantityBase: product.available_quantity_base,
            nextLotNumber: product.next_lot_number,
            nextExpiryDate: product.next_expiry_date,
          },
        ],
      };
    }),
  updateLine: (lineKey, patch) =>
    set((state) => ({ lines: state.lines.map((line) => (line.lineKey === lineKey ? { ...line, ...patch } : line)) })),
  removeLine: (lineKey) => set((state) => ({ lines: state.lines.filter((line) => line.lineKey !== lineKey) })),
  clear: () => set({ lines: [], orderDiscountAmount: "0", note: "" }),
  setOrderDiscountAmount: (value) => set({ orderDiscountAmount: value }),
  setNote: (value) => set({ note: value }),
}));

export function lineSubtotal(line: POSCartLine) {
  return Number(line.quantity || 0) * Number(line.unitPrice || 0);
}

export function lineTotal(line: POSCartLine) {
  return Math.max(lineSubtotal(line) - Number(line.discountAmount || 0), 0);
}

export function cartSubtotal(lines: POSCartLine[]) {
  return lines.reduce((sum, line) => sum + lineSubtotal(line), 0);
}

export function cartLineDiscount(lines: POSCartLine[]) {
  return lines.reduce((sum, line) => sum + Number(line.discountAmount || 0), 0);
}

export function cartTotal(lines: POSCartLine[], orderDiscountAmount: string) {
  return Math.max(lines.reduce((sum, line) => sum + lineTotal(line), 0) - Number(orderDiscountAmount || 0), 0);
}

export function hasPrescriptionItems(lines: POSCartLine[]) {
  return lines.some((line) => line.prescriptionRequired);
}

export function hasOverStockLine(lines: POSCartLine[]) {
  return lines.some((line) => Number(line.quantity || 0) * Number(line.factorToBase || 0) > Number(line.availableQuantityBase || 0));
}

function formatNumber(value: number) {
  return Number.isInteger(value) ? String(value) : value.toFixed(3).replace(/0+$/, "").replace(/\.$/, "");
}
