"use client";

import { Edit, PowerOff } from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { ProductDetailTabs } from "@/components/products/product-detail-tabs";
import { ProductStopSellingDialog } from "@/components/products/product-stop-selling-dialog";
import { ErrorState, ProductStatusBadge, ProductTypeBadge } from "@/components/products/product-ui";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useToast } from "@/components/ui/toast";
import { getProduct, stopSellingProduct } from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import { PRODUCT_PERMISSIONS, PRODUCT_QUERY_KEYS, PRODUCT_STATUS, productErrorMessage } from "@/lib/constants/products";

export default function ProductDetailPage() {
  const params = useParams<{ id: string }>();
  const productId = params.id;
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [stopOpen, setStopOpen] = useState(false);
  const canUpdate = hasPermission(PRODUCT_PERMISSIONS.update);
  const canStop = hasPermission(PRODUCT_PERMISSIONS.stopSelling);
  const product = useQuery({
    queryKey: PRODUCT_QUERY_KEYS.product(productId),
    queryFn: () => getProduct(productId),
  });
  const stopMutation = useMutation({
    mutationFn: () => stopSellingProduct(productId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.product(productId) });
      setStopOpen(false);
      toast({ title: "Đã ngừng kinh doanh sản phẩm", tone: "success" });
    },
    onError: (error) => toast({ title: "Không ngừng kinh doanh được", description: productErrorMessage(error), tone: "danger" }),
  });

  return (
    <DashboardLayout contentClassName="space-y-5">
      {product.isLoading ? <Skeleton className="h-48 w-full" /> : null}
      {product.isError ? <ErrorState error={product.error} onRetry={() => void product.refetch()} /> : null}
      {product.data ? (
        <>
          <Card>
            <CardHeader className="flex-col gap-4 md:flex-row md:items-start md:justify-between">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <ProductTypeBadge type={product.data.product_type} />
                  <ProductStatusBadge status={product.data.status} />
                </div>
                <h1 className="mt-3 break-words text-2xl font-semibold tracking-normal">{product.data.name}</h1>
                <div className="mt-1 font-mono text-sm text-muted-foreground">{product.data.code}</div>
              </div>
              <div className="flex flex-wrap gap-2">
                {canUpdate ? (
                  <Button asChild variant="outline">
                    <Link href={`/products/${productId}/edit`}>
                      <Edit className="h-4 w-4" />
                      Sửa
                    </Link>
                  </Button>
                ) : null}
                {canStop && product.data.status !== PRODUCT_STATUS.STOPPED ? (
                  <Button type="button" variant="warning" onClick={() => setStopOpen(true)}>
                    <PowerOff className="h-4 w-4" />
                    Ngừng kinh doanh
                  </Button>
                ) : null}
              </div>
            </CardHeader>
            <CardContent>
              <ProductDetailTabs product={product.data} />
            </CardContent>
          </Card>
          <ProductStopSellingDialog
            open={stopOpen}
            productName={product.data.name}
            loading={stopMutation.isPending}
            onOpenChange={setStopOpen}
            onConfirm={() => stopMutation.mutate()}
          />
        </>
      ) : null}
    </DashboardLayout>
  );
}
