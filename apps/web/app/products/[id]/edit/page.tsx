"use client";

import { useQuery } from "@tanstack/react-query";
import { useParams, useRouter } from "next/navigation";
import { useState } from "react";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { ProductForm, productToPayload } from "@/components/products/product-form";
import { ErrorState } from "@/components/products/product-ui";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useToast } from "@/components/ui/toast";
import { getProduct, updateProduct } from "@/lib/api/products";
import { PRODUCT_PAGE_LABELS, PRODUCT_QUERY_KEYS, productErrorMessage } from "@/lib/constants/products";
import type { ProductFormValues } from "@/lib/schemas/products";

export default function EditProductPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const { toast } = useToast();
  const [loading, setLoading] = useState(false);
  const [submitError, setSubmitError] = useState<unknown>(null);
  const productId = params.id;
  const product = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.product(productId),
    queryFn: () => getProduct(productId),
  });

  async function handleSubmit(values: ProductFormValues) {
    setLoading(true);
    setSubmitError(null);
    try {
      const updated = await updateProduct(productId, productToPayload(values));
      toast({ title: "Đã cập nhật sản phẩm", tone: "success" });
      router.push(`/products/${updated.id}`);
    } catch (error) {
      setSubmitError(error);
      toast({ title: "Không cập nhật được sản phẩm", description: productErrorMessage(error), tone: "danger" });
    } finally {
      setLoading(false);
    }
  }

  return (
    <DashboardLayout contentClassName="space-y-5">
      <Card>
        <CardHeader>
          <CardTitle>{PRODUCT_PAGE_LABELS.edit}</CardTitle>
        </CardHeader>
        <CardContent>
          {product.isLoading ? <Skeleton className="h-96 w-full" /> : null}
          {product.isError ? <ErrorState error={product.error} onRetry={() => void product.refetch()} /> : null}
          {product.data ? (
            <ProductForm mode="edit" initialProduct={product.data} loading={loading} error={submitError} onSubmit={handleSubmit} />
          ) : null}
        </CardContent>
      </Card>
    </DashboardLayout>
  );
}
