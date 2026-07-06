"use client";

import { Search, SlidersHorizontal } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import {
  PRODUCT_PAGE_LABELS,
  PRODUCT_STATUS,
  PRODUCT_STATUS_LABELS,
  PRODUCT_TYPE_LABELS,
  PRODUCT_TYPES,
} from "@/lib/constants/products";

export type ProductFiltersValue = {
  search: string;
  product_type: string;
  category_id: string;
  manufacturer_id: string;
  status: string;
  is_prescription: string;
};

export function ProductFilters({
  value,
  onChange,
  onReset,
}: {
  value: ProductFiltersValue;
  onChange: (value: ProductFiltersValue) => void;
  onReset: () => void;
}) {
  function setField<K extends keyof ProductFiltersValue>(field: K, nextValue: ProductFiltersValue[K]) {
    onChange({ ...value, [field]: nextValue });
  }

  return (
    <div className="space-y-3 rounded-md border bg-card p-4">
      <div className="relative">
        <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          className="h-11 pl-9"
          value={value.search}
          placeholder={PRODUCT_PAGE_LABELS.searchPlaceholder}
          onChange={(event) => setField("search", event.target.value)}
        />
      </div>
      <div className="grid gap-3 md:grid-cols-5">
        <Select value={value.product_type} onChange={(event) => setField("product_type", event.target.value)}>
          <option value="">Tất cả loại sản phẩm</option>
          <option value={PRODUCT_TYPES.DRUG}>{PRODUCT_TYPE_LABELS.drug}</option>
          <option value={PRODUCT_TYPES.NON_DRUG}>{PRODUCT_TYPE_LABELS.non_drug}</option>
        </Select>
        <Input
          value={value.category_id}
          placeholder="Nhóm hàng (ID)"
          onChange={(event) => setField("category_id", event.target.value)}
        />
        <Input
          value={value.manufacturer_id}
          placeholder="Nhà sản xuất (chưa hỗ trợ lọc list)"
          disabled
          onChange={(event) => setField("manufacturer_id", event.target.value)}
        />
        <Select value={value.status} onChange={(event) => setField("status", event.target.value)}>
          <option value="">Tất cả trạng thái</option>
          <option value={PRODUCT_STATUS.ACTIVE}>{PRODUCT_STATUS_LABELS.active}</option>
          <option value={PRODUCT_STATUS.STOPPED}>{PRODUCT_STATUS_LABELS.stopped}</option>
        </Select>
        <Select
          value={value.is_prescription}
          disabled={value.product_type === PRODUCT_TYPES.NON_DRUG}
          onChange={(event) => setField("is_prescription", event.target.value)}
        >
          <option value="">Kê đơn / không kê đơn</option>
          <option value="true">Thuốc kê đơn</option>
          <option value="false">Không kê đơn</option>
        </Select>
      </div>
      <div className="flex items-center justify-between gap-3 text-xs text-muted-foreground">
        <div className="flex items-center gap-2">
          <SlidersHorizontal className="h-4 w-4" />
          Lọc nhà sản xuất, kê đơn và sorting sẽ bật khi backend list API hỗ trợ.
        </div>
        <Button type="button" variant="outline" size="sm" onClick={onReset}>
          Xóa lọc
        </Button>
      </div>
    </div>
  );
}
