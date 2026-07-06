"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { ProductForm, productToPayload } from "@/components/products/product-form";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useToast } from "@/components/ui/toast";
import { createProduct, createProductBarcode, createProductPrice, listProductUnits } from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRICE_TYPES, PRODUCT_PAGE_LABELS, PRODUCT_PERMISSIONS, productErrorMessage } from "@/lib/constants/products";
import type { ProductFormValues } from "@/lib/schemas/products";

export default function NewProductPage() {
  const router = useRouter();
  const { toast } = useToast();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<unknown>(null);
  const canManagePrice = hasPermission(PRODUCT_PERMISSIONS.managePrice);

  async function handleSubmit(values: ProductFormValues) {
    setLoading(true);
    setError(null);
    try {
      const product = await createProduct(productToPayload(values));
      let childWarning = "";
      try {
        const units = await listProductUnits(product.id);
        const baseUnit = units.find((unit) => unit.is_base) ?? units[0];
        if (values.initial_barcode?.trim()) {
          await createProductBarcode(product.id, {
            code: values.initial_barcode.trim(),
            product_unit_id: baseUnit?.id,
            is_default: true,
          });
        }
        if (canManagePrice && values.initial_price?.trim() && baseUnit?.id) {
          await createProductPrice(product.id, {
            product_unit_id: baseUnit.id,
            price_type: PRICE_TYPES.RETAIL,
            price: values.initial_price.trim(),
            currency: "VND",
            starts_at: new Date().toISOString(),
            reason: "Tạo sản phẩm",
          });
        }
      } catch (childError) {
        childWarning = productErrorMessage(childError);
      }
      toast({
        title: "Đã tạo sản phẩm",
        description: childWarning ? `Sản phẩm đã tạo, cần kiểm tra dữ liệu phụ: ${childWarning}` : undefined,
        tone: childWarning ? "warning" : "success",
      });
      router.push(`/products/${product.id}`);
    } catch (submitError) {
      setError(submitError);
      toast({ title: "Không tạo được sản phẩm", description: productErrorMessage(submitError), tone: "danger" });
    } finally {
      setLoading(false);
    }
  }

  return (
    <DashboardLayout contentClassName="space-y-5">
      <Card>
        <CardHeader>
          <CardTitle>{PRODUCT_PAGE_LABELS.addProduct}</CardTitle>
        </CardHeader>
        <CardContent>
          <ProductForm mode="create" loading={loading} error={error} onSubmit={handleSubmit} />
        </CardContent>
      </Card>
    </DashboardLayout>
  );
}
