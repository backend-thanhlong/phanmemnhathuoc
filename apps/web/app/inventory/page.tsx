"use client";

import { Search } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";

import { DashboardLayout } from "@/components/app/dashboard-layout";
import { EmptyState, ErrorState, Money, Quantity } from "@/components/inventory/inventory-ui";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableContainer, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  listExpired,
  listInventoryStock,
  listLowStock,
  listNearExpiry,
  listPurchasePriceComparison,
  listSupplierDebtReport,
  type InventoryStock,
  type PriceComparison,
  type SupplierDebt,
} from "@/lib/api/inventory";
import { useAuthStore } from "@/lib/auth/store";
import { INVENTORY_LABELS, INVENTORY_QUERY_KEYS, STOCK_ALERT_LABELS } from "@/lib/constants/inventory";

export default function InventoryPage() {
  const branches = useAuthStore((state) => state.branches);
  const activeBranchId = useAuthStore((state) => state.activeBranchId);
  const [branchId, setBranchId] = useState(activeBranchId ?? "");
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [threshold, setThreshold] = useState("10");

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(timeout);
  }, [search]);

  const stockParams = useMemo(() => ({ branch_id: branchId, search: debouncedSearch, page_size: 50 }), [branchId, debouncedSearch]);
  const stock = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.inventory, stockParams],
    queryFn: () => listInventoryStock(stockParams),
  });
  const nearExpiry = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.nearExpiry, branchId],
    queryFn: () => listNearExpiry({ branch_id: branchId, days: 90 }),
  });
  const expired = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.expired, branchId],
    queryFn: () => listExpired({ branch_id: branchId }),
  });
  const lowStock = useQuery({
    queryKey: [...INVENTORY_QUERY_KEYS.lowStock, branchId, threshold],
    queryFn: () => listLowStock({ branch_id: branchId, threshold }),
  });
  const supplierDebt = useQuery({
    queryKey: INVENTORY_QUERY_KEYS.supplierDebtReport,
    queryFn: () => listSupplierDebtReport({ include_zero: false }),
  });
  const priceComparison = useQuery({
    queryKey: INVENTORY_QUERY_KEYS.priceComparison,
    queryFn: () => listPurchasePriceComparison(),
  });

  return (
    <DashboardLayout contentClassName="space-y-5">
      <div>
        <h1 className="text-2xl font-semibold tracking-normal">{INVENTORY_LABELS.inventoryTitle}</h1>
        <p className="mt-1 max-w-3xl text-sm text-muted-foreground">{INVENTORY_LABELS.inventorySubtitle}</p>
      </div>

      <Card>
        <CardContent className="grid gap-3 pt-5 md:grid-cols-[1fr_220px_180px]">
          <div className="relative">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input value={search} onChange={(event) => setSearch(event.target.value)} placeholder={INVENTORY_LABELS.searchInventory} className="pl-9" />
          </div>
          <Select value={branchId} onChange={(event) => setBranchId(event.target.value)}>
            <option value="">Tất cả chi nhánh</option>
            {branches.map((branch) => (
              <option key={branch.id} value={branch.id}>
                {branch.name}
              </option>
            ))}
          </Select>
          <Input value={threshold} inputMode="decimal" onChange={(event) => setThreshold(event.target.value)} placeholder="Ngưỡng tồn thấp" />
        </CardContent>
      </Card>

      <Tabs defaultValue="stock">
        <TabsList>
          <TabsTrigger value="stock">{STOCK_ALERT_LABELS.all}</TabsTrigger>
          <TabsTrigger value="near">{STOCK_ALERT_LABELS.nearExpiry}</TabsTrigger>
          <TabsTrigger value="expired">{STOCK_ALERT_LABELS.expired}</TabsTrigger>
          <TabsTrigger value="low">{STOCK_ALERT_LABELS.lowStock}</TabsTrigger>
          <TabsTrigger value="debt">{STOCK_ALERT_LABELS.supplierDebt}</TabsTrigger>
          <TabsTrigger value="price">{STOCK_ALERT_LABELS.priceComparison}</TabsTrigger>
        </TabsList>

        <TabsContent value="stock">
          <InventoryCard title="Tồn kho theo lô" description="Số lượng tồn quy đổi theo đơn vị cơ sở." query={stock} />
        </TabsContent>
        <TabsContent value="near">
          <InventoryCard title="Thuốc cận hạn" description="Lô còn tồn và hết hạn trong 90 ngày tới." query={nearExpiry} tone="warning" />
        </TabsContent>
        <TabsContent value="expired">
          <InventoryCard title="Thuốc đã hết hạn" description="Lô còn tồn nhưng hạn dùng đã qua." query={expired} tone="danger" />
        </TabsContent>
        <TabsContent value="low">
          <InventoryCard title="Hàng tồn thấp" description="Sản phẩm có tồn cơ sở nhỏ hơn ngưỡng đang chọn." query={lowStock} tone="warning" />
        </TabsContent>
        <TabsContent value="debt">
          <SupplierDebtCard query={supplierDebt} />
        </TabsContent>
        <TabsContent value="price">
          <PriceComparisonCard query={priceComparison} />
        </TabsContent>
      </Tabs>
    </DashboardLayout>
  );
}

function InventoryCard({
  title,
  description,
  query,
  tone = "muted",
}: {
  title: string;
  description: string;
  query: ReturnType<typeof useQuery<InventoryStock[]>>;
  tone?: "muted" | "warning" | "danger";
}) {
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <div>
          <CardTitle>{title}</CardTitle>
          <CardDescription>{description}</CardDescription>
        </div>
        <Badge tone={tone}>{query.data?.length ?? 0} dòng</Badge>
      </CardHeader>
      <CardContent>
        {query.isError ? (
          <ErrorState error={query.error} onRetry={() => void query.refetch()} />
        ) : query.isLoading ? (
          <EmptyState title={INVENTORY_LABELS.loading} />
        ) : query.data?.length ? (
          <TableContainer>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Mã hàng</TableHead>
                  <TableHead>Sản phẩm</TableHead>
                  <TableHead>Chi nhánh</TableHead>
                  <TableHead>Số lô</TableHead>
                  <TableHead>Hạn dùng</TableHead>
                  <TableHead className="text-right">Tồn</TableHead>
                  <TableHead className="text-right">Giá nhập</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {query.data.map((item, index) => (
                  <TableRow key={`${item.inventory_lot_id || item.product_id}-${index}`}>
                    <TableCell className="font-medium">{item.product_code}</TableCell>
                    <TableCell>{item.product_name}</TableCell>
                    <TableCell>{item.branch_name}</TableCell>
                    <TableCell>{item.lot_number || "-"}</TableCell>
                    <TableCell>{formatDate(item.expiry_date)}</TableCell>
                    <TableCell className="text-right">
                      <Quantity value={item.quantity_base} unit={item.base_unit_name} />
                    </TableCell>
                    <TableCell className="text-right">{item.purchase_price ? <Money value={item.purchase_price} /> : "-"}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        ) : (
          <EmptyState title={INVENTORY_LABELS.emptyInventory} />
        )}
      </CardContent>
    </Card>
  );
}

function SupplierDebtCard({ query }: { query: ReturnType<typeof useQuery<SupplierDebt[]>> }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Công nợ theo nhà cung cấp</CardTitle>
        <CardDescription>Chỉ hiển thị nhà cung cấp còn phát sinh công nợ.</CardDescription>
      </CardHeader>
      <CardContent>
        {query.isError ? (
          <ErrorState error={query.error} onRetry={() => void query.refetch()} />
        ) : query.isLoading ? (
          <EmptyState title={INVENTORY_LABELS.loading} />
        ) : query.data?.length ? (
          <TableContainer>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Mã NCC</TableHead>
                  <TableHead>Nhà cung cấp</TableHead>
                  <TableHead className="text-right">Tổng nhập</TableHead>
                  <TableHead className="text-right">Đã trả</TableHead>
                  <TableHead className="text-right">Còn phải trả</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {query.data.map((item) => (
                  <TableRow key={item.supplier_id}>
                    <TableCell className="font-medium">{item.supplier_code}</TableCell>
                    <TableCell>{item.supplier_name}</TableCell>
                    <TableCell className="text-right">
                      <Money value={item.total_purchased} />
                    </TableCell>
                    <TableCell className="text-right">
                      <Money value={item.total_paid} />
                    </TableCell>
                    <TableCell className="text-right font-medium text-danger">
                      <Money value={item.debt_amount} />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        ) : (
          <EmptyState title="Không có công nợ nhà cung cấp" />
        )}
      </CardContent>
    </Card>
  );
}

function PriceComparisonCard({ query }: { query: ReturnType<typeof useQuery<PriceComparison[]>> }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Biến động giá nhập</CardTitle>
        <CardDescription>So sánh giá nhập thấp nhất, cao nhất, trung bình theo nhà cung cấp.</CardDescription>
      </CardHeader>
      <CardContent>
        {query.isError ? (
          <ErrorState error={query.error} onRetry={() => void query.refetch()} />
        ) : query.isLoading ? (
          <EmptyState title={INVENTORY_LABELS.loading} />
        ) : query.data?.length ? (
          <TableContainer>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Mã hàng</TableHead>
                  <TableHead>Sản phẩm</TableHead>
                  <TableHead>Nhà cung cấp</TableHead>
                  <TableHead>Đơn vị</TableHead>
                  <TableHead className="text-right">Thấp nhất</TableHead>
                  <TableHead className="text-right">Cao nhất</TableHead>
                  <TableHead className="text-right">Trung bình</TableHead>
                  <TableHead>Lần nhập cuối</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {query.data.map((item) => (
                  <TableRow key={`${item.product_id}-${item.supplier_id}-${item.unit_name}`}>
                    <TableCell className="font-medium">{item.product_code}</TableCell>
                    <TableCell>{item.product_name}</TableCell>
                    <TableCell>{item.supplier_name}</TableCell>
                    <TableCell>{item.unit_name}</TableCell>
                    <TableCell className="text-right">
                      <Money value={item.min_price} />
                    </TableCell>
                    <TableCell className="text-right">
                      <Money value={item.max_price} />
                    </TableCell>
                    <TableCell className="text-right">
                      <Money value={item.avg_price} />
                    </TableCell>
                    <TableCell>{formatDate(item.last_received_at)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        ) : (
          <EmptyState title="Chưa có dữ liệu so sánh giá nhập" />
        )}
      </CardContent>
    </Card>
  );
}

function formatDate(value?: string) {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString("vi-VN");
}
