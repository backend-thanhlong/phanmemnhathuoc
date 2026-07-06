"use client";

import { FileDown, Plus } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { ProductCreateDialog } from "@/components/products/product-create-dialog";
import { ProductExportButton } from "@/components/products/product-export-button";
import { ProductFilters, type ProductFiltersValue } from "@/components/products/product-filters";
import { ProductImportDialog } from "@/components/products/product-import-dialog";
import { ProductStopSellingDialog } from "@/components/products/product-stop-selling-dialog";
import { ProductTable } from "@/components/products/product-table";
import { ErrorState } from "@/components/products/product-ui";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useToast } from "@/components/ui/toast";
import {
  deleteProduct,
  downloadProductImportTemplate,
  listProducts,
  stopSellingProduct,
  type ProductStatus,
  type ProductSummary,
  type ProductType,
} from "@/lib/api/products";
import { hasPermission } from "@/lib/auth/store";
import {
  PRODUCT_PAGE_LABELS,
  PRODUCT_PERMISSIONS,
  PRODUCT_QUERY_KEYS,
  productErrorMessage,
} from "@/lib/constants/products";
import { saveBlob } from "@/components/products/product-ui";

const defaultFilters: ProductFiltersValue = {
  search: "",
  product_type: "",
  category_id: "",
  manufacturer_id: "",
  status: "",
  is_prescription: "",
};

export default function ProductsPage() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [filters, setFilters] = useState(defaultFilters);
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [page, setPage] = useState(1);
  const [createOpen, setCreateOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);
  const [stopProduct, setStopProduct] = useState<ProductSummary | null>(null);
  const canCreate = hasPermission(PRODUCT_PERMISSIONS.create);
  const canImport = hasPermission(PRODUCT_PERMISSIONS.import);
  const canExport = hasPermission(PRODUCT_PERMISSIONS.export);

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebouncedSearch(filters.search), 300);
    return () => window.clearTimeout(timeout);
  }, [filters.search]);

  const queryParams = useMemo(
    () => ({
      search: debouncedSearch,
      product_type: filters.product_type as ProductType | "",
      category_id: filters.category_id,
      status: filters.status as ProductStatus | "",
      page,
      page_size: 20,
    }),
    [debouncedSearch, filters.category_id, filters.product_type, filters.status, page],
  );
  const products = useQuery({
    queryKey: [...PRODUCT_QUERY_KEYS.products, queryParams],
    queryFn: () => listProducts(queryParams),
  });
  const stopMutation = useMutation({
    mutationFn: (id: string) => stopSellingProduct(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.products });
      setStopProduct(null);
      toast({ title: "Đã ngừng kinh doanh sản phẩm", tone: "success" });
    },
    onError: (error) => toast({ title: "Không ngừng kinh doanh được", description: productErrorMessage(error), tone: "danger" }),
  });
  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteProduct(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.products });
      toast({ title: "Đã xóa mềm sản phẩm", tone: "success" });
    },
    onError: (error) => toast({ title: "Không xóa được sản phẩm", description: productErrorMessage(error), tone: "danger" }),
  });

  async function handleTemplateDownload() {
    try {
      const response = await downloadProductImportTemplate();
      saveBlob(response.blob, response.fileName ?? "products-import-template.xlsx");
    } catch (error) {
      toast({ title: "Không tải được file mẫu", description: productErrorMessage(error), tone: "danger" });
    }
  }

  return (
    <DashboardLayout contentClassName="space-y-5">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-normal">{PRODUCT_PAGE_LABELS.title}</h1>
          <p className="mt-1 max-w-3xl text-sm text-muted-foreground">{PRODUCT_PAGE_LABELS.listSubtitle}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {canCreate ? (
            <Button type="button" onClick={() => setCreateOpen(true)}>
              <Plus className="h-4 w-4" />
              {PRODUCT_PAGE_LABELS.addProduct}
            </Button>
          ) : null}
          {canImport ? (
            <>
              <Button type="button" variant="outline" onClick={() => setImportOpen(true)}>
                {PRODUCT_PAGE_LABELS.importExcel}
              </Button>
              <Button type="button" variant="outline" onClick={() => void handleTemplateDownload()}>
                <FileDown className="h-4 w-4" />
                {PRODUCT_PAGE_LABELS.importTemplate}
              </Button>
            </>
          ) : null}
          {canExport ? <ProductExportButton filters={filters} /> : null}
        </div>
      </div>

      <ProductFilters
        value={filters}
        onChange={(value) => {
          setPage(1);
          setFilters(value);
        }}
        onReset={() => {
          setPage(1);
          setFilters(defaultFilters);
        }}
      />

      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <div>
            <CardTitle>Danh sách sản phẩm</CardTitle>
            <CardDescription>
              {products.data ? `${products.data.total} sản phẩm phù hợp` : "Đang tải danh sách sản phẩm"}
            </CardDescription>
          </div>
        </CardHeader>
        <CardContent>
          {products.isError ? (
            <ErrorState error={products.error} onRetry={() => void products.refetch()} />
          ) : (
            <ProductTable
              items={products.data?.data ?? []}
              loading={products.isLoading}
              onStopSelling={setStopProduct}
              onDelete={(product) => {
                const confirmed = window.confirm(`Xóa mềm sản phẩm "${product.name}"?`);
                if (confirmed) {
                  deleteMutation.mutate(product.id);
                }
              }}
            />
          )}
          <div className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="text-sm text-muted-foreground">
              Trang {products.data?.page ?? page} / {products.data?.total_pages ?? 1}
            </div>
            <div className="flex gap-2">
              <Button type="button" variant="outline" disabled={page <= 1 || products.isLoading} onClick={() => setPage((current) => Math.max(1, current - 1))}>
                Trước
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={products.isLoading || page >= (products.data?.total_pages ?? 1)}
                onClick={() => setPage((current) => current + 1)}
              >
                Sau
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <ProductCreateDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={() => void queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.products })}
      />
      <ProductImportDialog
        open={importOpen}
        onOpenChange={setImportOpen}
        onImported={() => void queryClient.invalidateQueries({ queryKey: PRODUCT_QUERY_KEYS.products })}
      />
      <ProductStopSellingDialog
        open={Boolean(stopProduct)}
        productName={stopProduct?.name}
        loading={stopMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setStopProduct(null);
          }
        }}
        onConfirm={() => stopProduct && stopMutation.mutate(stopProduct.id)}
      />
    </DashboardLayout>
  );
}
