"use client";

import { useState } from "react";

import { Button } from "@/components/ui/button";
import { exportProducts, type ProductStatus, type ProductType } from "@/lib/api/products";
import type { ProductFiltersValue } from "@/components/products/product-filters";
import { DownloadButtonContent, saveBlob } from "@/components/products/product-ui";
import { PRODUCT_PAGE_LABELS, productErrorMessage } from "@/lib/constants/products";
import { useToast } from "@/components/ui/toast";

export function ProductExportButton({ filters }: { filters: ProductFiltersValue }) {
  const { toast } = useToast();
  const [loading, setLoading] = useState(false);

  async function handleExport() {
    setLoading(true);
    try {
      const result = await exportProducts({
        search: filters.search,
        product_type: filters.product_type as ProductType | "",
        category_id: filters.category_id,
        status: filters.status as ProductStatus | "",
      });
      const fallback = `danh-muc-thuoc-hang-hoa-${new Date().toISOString().slice(0, 10)}.xlsx`;
      saveBlob(result.blob, result.fileName ?? fallback);
      toast({ title: "Đã xuất file Excel", tone: "success" });
    } catch (error) {
      toast({ title: "Không xuất được file", description: productErrorMessage(error), tone: "danger" });
    } finally {
      setLoading(false);
    }
  }

  return (
    <Button type="button" variant="outline" onClick={handleExport} disabled={loading}>
      <DownloadButtonContent loading={loading} label={PRODUCT_PAGE_LABELS.exportExcel} />
    </Button>
  );
}
